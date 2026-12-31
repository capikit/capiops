package app

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// The cost of a password, the same as in the others of the family (Argon2id, as
// OWASP recommends). Each hash says its own, so this can grow later.
const (
	hashTime   = 2
	hashMemory = 19 * 1024 // in KiB
	hashSize   = 32
	saltSize   = 16

	// A hash is slow on purpose, so only some are made at the same time, and
	// nobody waits for their turn forever.
	mostHashing = 2
)

var turnToHash = 10 * time.Second

const (
	shortest = 10  // characters, as the password of the vault
	longest  = 256 // bytes, because a huge one would only cost more
)

// ErrBusy is for when too many passwords are checked at once.
var ErrBusy = errors.New("too many people are signing in at the same time: try again in a moment")

func encodeHash(password string, salt []byte) string {
	sum := argon2.IDKey([]byte(password), salt, hashTime, hashMemory, 1, hashSize)
	b := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=1$%s$%s", argon2.Version, hashMemory, hashTime, b.EncodeToString(salt), b.EncodeToString(sum))
}

func isPassword(hash, password string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var memory, times uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &times, &threads); err != nil {
		return false
	}
	salt, bad := base64.RawStdEncoding.DecodeString(parts[4])
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	// Only a whole hash is compared: an empty one would be like anything.
	if err != nil || bad != nil || len(want) < 16 || len(salt) < 8 || times < 1 || times > 16 || threads < 1 || memory > 1<<20 {
		return false
	}
	return subtle.ConstantTimeCompare(argon2.IDKey([]byte(password), salt, times, memory, threads, uint32(len(want))), want) == 1
}

// noPassword is what a password is compared with when there is no user, or they
// have none, so that the answer takes as long. No password is this one.
var noPassword = fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=1$%s$%s", argon2.Version, hashMemory, hashTime,
	base64.RawStdEncoding.EncodeToString(make([]byte, saltSize)), base64.RawStdEncoding.EncodeToString(make([]byte, hashSize)))

// hashing waits for a turn to make a hash.
func (h *Home) hashing(ctx context.Context, do func()) error {
	late := time.NewTimer(turnToHash)
	defer late.Stop()
	select {
	case h.hashes <- struct{}{}:
	case <-late.C:
		return ErrBusy
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-h.hashes }()
	do()
	return nil
}

func (h *Home) hashOf(ctx context.Context, password string) (hash string, err error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	err = h.hashing(ctx, func() { hash = encodeHash(password, salt) })
	return hash, err
}

func (h *Home) isPassword(ctx context.Context, hash, password string) (is bool, err error) {
	if hash == "" {
		hash = noPassword
	}
	err = h.hashing(ctx, func() { is = isPassword(hash, password) })
	return is, err
}

// checkNewPassword looks at one that somebody chooses.
func checkNewPassword(name, password string) error {
	switch {
	case utf8.RuneCountInString(password) < shortest:
		return Wrong("password", fmt.Errorf("use at least %d characters", shortest))
	case len(password) > longest:
		return Wrong("password", fmt.Errorf("use at most %d characters", longest))
	case strings.EqualFold(password, name):
		return Wrong("password", errors.New("the password cannot be the name"))
	}
	return nil
}

// codeLetters have none that looks like another one, as O and 0, or I, L and 1.
const codeLetters = "23456789ABCDEFGHJKMNPQRSTVWXYZ"

const (
	codeSize  = 16 // with 30 letters, more than 78 bits
	codeGroup = 4
)

// NewCode is one that a person types: ABCD-EFGH-JKMN-PQRS.
func NewCode() string {
	var b strings.Builder
	for n, one := 0, make([]byte, 1); n < codeSize; {
		_, _ = rand.Read(one) // it never fails
		if int(one[0]) >= 256/len(codeLetters)*len(codeLetters) {
			continue // so that no letter comes more often
		}
		if n > 0 && n%codeGroup == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(codeLetters[int(one[0])%len(codeLetters)])
		n++
	}
	return b.String()
}

// hashCode is what is kept of a code. It does not matter if it was typed in small
// letters, or without the lines.
func hashCode(code string) []byte {
	return Hash("code " + strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, strings.ToUpper(code)))
}
