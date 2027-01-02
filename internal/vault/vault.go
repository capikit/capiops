// Package vault seals secrets with one master password for all projects.
//
// The password becomes a key with Argon2id. That key only opens the home key,
// which is random. The home key opens the key of each project, random too, which
// seals what is of it with AES-256-GCM. So the databases alone reveal nothing, a
// new password only seals the home key again, and a project can go to another
// home without taking the key of the others.
package vault

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/capikit/capiops/internal/store"
	"golang.org/x/crypto/argon2"
)

// EnvPassword opens the vault without asking, and EnvFile says which file has
// the password.
const (
	EnvPassword = "CAPIOPS_MASTER_PASSWORD"
	EnvFile     = "CAPIOPS_MASTER_PASSWORD_FILE"
)

// MinPassword is how many characters a master password has at least.
const MinPassword = 10

// sealedAs is inside of every value that was ever closed, so it never changes.
const sealedAs = "capiops:"

var (
	ErrLocked   = errors.New("the vault is closed: the master password is missing")
	ErrPassword = errors.New("that is not the master password of this vault")
	ErrNoVault  = errors.New("there is no vault yet: create it with `cops vault init`")
	ErrExists   = errors.New("there is already a vault")
	// ErrServer is for a program that is not the server, or for one that lost its key.
	ErrServer = errors.New("only the server opens this vault, with a key of its own that is not here: use it with `cops login`, or in the browser")
	ErrKey    = errors.New("the key of this server is not the one of its vault: bring a backup back in an empty server")
	// ErrAlone is for what only makes sense with a master password.
	ErrAlone = errors.New("the vault of a server opens by itself, so it has no master password")
	ErrShort = fmt.Errorf("the master password needs at least %d characters", MinPassword)
)

// params go beside the sealed key, so they can become stronger later.
type params struct {
	Salt    []byte `json:"salt"`
	Time    uint32 `json:"time"`
	Memory  uint32 `json:"memory_kib"`
	Threads uint8  `json:"threads"`
	// Server says that the password is the key of a server, that nobody knows.
	Server bool `json:"server,omitempty"`
}

func (p params) key(password string) []byte {
	return argon2.IDKey([]byte(password), p.Salt, p.Time, p.Memory, p.Threads, 32)
}

type Vault struct {
	store *store.Home

	mu       sync.Mutex
	password string // from the environment, not tried yet
	keyFile  string // where a server keeps its key
	key      string // of a server
	data     cipher.AEAD
	raw      []byte
	recalled bool // opened by Recall, and only for as long as it is remembered
}

// New takes the password out of the environment, so the programs that capiops
// starts do not receive it. keyFile is where a server keeps its key, if it is
// one: any other computer has no such file.
func New(s *store.Home, keyFile string) (*Vault, error) {
	password, err := FromEnv()
	_ = os.Unsetenv(EnvPassword)
	key, bad := serverKey(keyFile)
	return &Vault{store: s, password: password, keyFile: keyFile, key: key}, errors.Join(err, bad)
}

// FromEnv is the password that the environment gives, or nothing.
func FromEnv() (string, error) { return SecretFromEnv(EnvPassword) }

// SecretFromEnv is what a variable has or, with _FILE at the end of its name, what
// is in a file.
func SecretFromEnv(name string) (string, error) {
	value, path := os.Getenv(name), os.Getenv(name+"_FILE")
	if value != "" || path == "" {
		return value, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("%s_FILE: %w", name, err)
	}
	if value = strings.TrimRight(string(b), "\r\n"); value == "" {
		return "", fmt.Errorf("%s_FILE: %s is empty", name, path)
	}
	return value, nil
}

// OpenWith opens one with a password, apart from any other that is in use.
func OpenWith(ctx context.Context, s *store.Home, password string) (*Vault, error) {
	v := &Vault{store: s}
	return v, v.Open(ctx, password)
}

// CreateWith makes the vault of another home.
func CreateWith(ctx context.Context, s *store.Home, password string) (*Vault, error) {
	v := &Vault{store: s}
	return v, v.Create(ctx, password)
}

type Status struct {
	Exists bool `json:"exists"`
	Open   bool `json:"open"`
	// Alone is of a server, that opens it without a master password.
	Alone bool `json:"alone"`
}

func (v *Vault) Status(ctx context.Context) (Status, error) {
	p, _, err := v.sealed(ctx)
	if errors.Is(err, ErrNoVault) {
		return Status{}, nil
	}
	if err != nil {
		return Status{}, err
	}
	_, err = v.cipher(ctx)
	if errors.Is(err, ErrLocked) || errors.Is(err, ErrServer) || errors.Is(err, ErrKey) {
		err = nil
	}
	return Status{Exists: true, Open: v.IsOpen(), Alone: p.Server}, err
}

// IsOpen says whether the password was already given.
func (v *Vault) IsOpen() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.data != nil
}

// Create makes the vault, when there is none. An empty password means
// the one of the environment.
func (v *Vault) Create(ctx context.Context, password string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, _, err := v.store.VaultKey(ctx); err == nil {
		return ErrExists
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	if password == "" {
		password = v.password
	}
	if password == "" && v.key == "" {
		return ErrLocked
	}
	raw := random(32)
	if err := v.save(ctx, password, raw, false); err != nil {
		return err
	}
	return v.use(raw)
}

// Open tries a password. The one of a server needs none.
func (v *Vault) Open(ctx context.Context, password string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.open(ctx, password)
}

// ChangePassword seals the data key with another password. The secrets stay.
func (v *Vault) ChangePassword(ctx context.Context, password string) error {
	if _, err := v.cipher(ctx); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.key != "" {
		return ErrAlone
	}
	return v.save(ctx, password, v.raw, true)
}

// save closes the data key with the password or, in a server, with its key.
func (v *Vault) save(ctx context.Context, password string, raw []byte, replace bool) error {
	if v.key != "" {
		password = v.key
	}
	if len([]rune(password)) < MinPassword {
		return ErrShort
	}
	// The second recommended option of RFC 9106: 64 MiB, three passes.
	p := params{Salt: random(16), Time: 3, Memory: 64 << 10, Threads: 4, Server: v.key != ""}
	kek, err := aead(p.key(password))
	if err != nil {
		return err
	}
	text, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return v.store.SetVaultKey(ctx, string(text), seal(kek, raw, "data-key"), replace)
}

func (v *Vault) open(ctx context.Context, password string) error {
	p, _, err := v.sealed(ctx)
	if err != nil {
		return err
	}
	if p.Server {
		if password = v.key; password == "" {
			return ErrServer
		}
	}
	raw, err := v.unwrap(ctx, password)
	if p.Server && errors.Is(err, ErrPassword) {
		return ErrKey
	}
	if err != nil {
		return err
	}
	if !p.Server && v.key != "" { // from now on the server opens it alone
		if err := v.save(ctx, "", raw, true); err != nil {
			return err
		}
	}
	return v.use(raw)
}

// sealed is what the database has.
func (v *Vault) sealed(ctx context.Context) (p params, wrapped []byte, err error) {
	text, wrapped, err := v.store.VaultKey(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return p, nil, ErrNoVault
	}
	if err == nil {
		err = json.Unmarshal([]byte(text), &p)
	}
	return p, wrapped, err
}

// unwrap gives the data key to who has the password.
func (v *Vault) unwrap(ctx context.Context, password string) ([]byte, error) {
	p, wrapped, err := v.sealed(ctx)
	if err != nil {
		return nil, err
	}
	kek, err := aead(p.key(password))
	if err != nil {
		return nil, err
	}
	raw, err := unseal(kek, wrapped, "data-key")
	if err != nil {
		return nil, ErrPassword
	}
	return raw, nil
}

// Password gives the password for a backup: the one of the vault, or any good
// one when there is no vault or it has no password, as in a server. An empty one means the one of the environment. A
// closed vault stays closed.
func (v *Vault) Password(ctx context.Context, password string) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if password == "" {
		password = v.password
	}
	if password == "" {
		return "", ErrLocked
	}
	p, _, err := v.sealed(ctx)
	if err == nil && !p.Server {
		_, err = v.unwrap(ctx, password)
	} else if err == nil || errors.Is(err, ErrNoVault) {
		err = nil
		if len([]rune(password)) < MinPassword {
			err = ErrShort
		}
	}
	return password, err
}

func (v *Vault) use(raw []byte) error {
	data, err := aead(raw)
	if err != nil {
		return err
	}
	v.data, v.raw, v.password = data, raw, ""
	return nil
}

// cipher opens the vault with the password of the environment the first time
// that something needs it.
func (v *Vault) cipher(ctx context.Context) (cipher.AEAD, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.data != nil {
		return v.data, nil
	}
	p, _, err := v.sealed(ctx)
	if err != nil {
		return nil, err
	}
	if v.password == "" && !p.Server {
		return nil, ErrLocked
	}
	if err := v.open(ctx, v.password); err != nil {
		return nil, err
	}
	return v.data, nil
}

func aead(key []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(b)
}

func seal(c cipher.AEAD, value []byte, about string) []byte {
	return c.Seal(nil, nil, value, []byte(sealedAs+about))
}

func unseal(c cipher.AEAD, sealed []byte, about string) ([]byte, error) {
	return c.Open(nil, nil, sealed, []byte(sealedAs+about))
}

func random(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b) // never fails since Go 1.24
	return b
}

// Seal closes a value that is of all projects, as Project.Seal does for one.
func (v *Vault) Seal(ctx context.Context, value []byte, about string) ([]byte, error) {
	c, err := v.cipher(ctx)
	if err != nil {
		return nil, err
	}
	return seal(c, value, "home:"+about), nil
}

func (v *Vault) Unseal(ctx context.Context, sealed []byte, about string) ([]byte, error) {
	c, err := v.cipher(ctx)
	if err != nil {
		return nil, err
	}
	return unseal(c, sealed, "home:"+about)
}
