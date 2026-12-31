// Package update brings this program to another release of GitHub.
//
// A release has one file for each platform, their sums (SHA256SUMS) and the
// signature of the sums, that its owner makes outside of GitHub. Who could
// change the files of a release could change the sums too, but not sign them. The
// signature also says of which program and version it is.
package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"aead.dev/minisign"
)

const (
	repository = "capikit/capiops"
	sumsFile   = "SHA256SUMS"
	signature  = sumsFile + ".minisig"
)

// They are variables only for the tests, and nothing outside of the program
// changes them.
var (
	API      = "https://api.github.com"
	Download = "https://github.com"
)

// Key is the public one of who signs the releases, the same of deploy/install.sh.
//
//go:embed release.pub
var Key string

var ErrNone = errors.New("there is no release yet")

var form = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(-[0-9A-Za-z.]+)?$`)

// Valid says whether it is the version of a release, as v1.2.3. A build of your
// own has another.
func Valid(version string) bool { return form.MatchString(version) }

// Newer says whether a comes after b. A trial (v1.2.3-rc.1) comes before its
// release.
func Newer(a, b string) bool {
	x, y := form.FindStringSubmatch(a), form.FindStringSubmatch(b)
	if x == nil || y == nil {
		return x != nil
	}
	for i := 1; i <= 3; i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m > n
		}
	}
	if x[4] == "" || y[4] == "" {
		return x[4] == "" && y[4] != ""
	}
	return x[4] > y[4]
}

type Release struct {
	Version   string    `json:"tag_name"`
	Published time.Time `json:"published_at"`
	URL       string    `json:"html_url"`
	Trial     bool      `json:"prerelease"`
	Draft     bool      `json:"draft"`
	Files     []struct {
		Name string `json:"name"`
	} `json:"assets"`
}

// Releases are the ones that can be installed, the newest first. One that is not
// signed yet is not there.
func Releases(ctx context.Context) ([]Release, error) {
	text, err := get(ctx, API+"/repos/"+repository+"/releases?per_page=50", 16<<20)
	if err != nil {
		return nil, fmt.Errorf("could not ask GitHub for the releases: %w", err)
	}
	var all []Release
	if err := json.Unmarshal(text, &all); err != nil {
		return nil, fmt.Errorf("could not read the releases of GitHub: %w", err)
	}
	all = slices.DeleteFunc(all, func(r Release) bool {
		signed := false
		for _, f := range r.Files {
			signed = signed || f.Name == signature
		}
		return r.Draft || r.Trial || !signed || !Valid(r.Version)
	})
	slices.SortStableFunc(all, func(a, b Release) int {
		switch {
		case Newer(a.Version, b.Version):
			return -1
		case Newer(b.Version, a.Version):
			return 1
		}
		return 0
	})
	if len(all) == 0 {
		return nil, ErrNone
	}
	return all, nil
}

// Sum is the SHA-256 of a release for this computer, of which the signature was
// checked. Only Signed makes one.
type Sum struct{ version, hex string }

// Signed checks who signed a release.
func Signed(ctx context.Context, version string) (Sum, error) {
	if !Valid(version) {
		return Sum{}, fmt.Errorf("%q is not a version, as v1.2.3", version)
	}
	text, err := sum(ctx, base(version), version)
	return Sum{version, text}, err
}

func base(version string) string {
	return Download + "/" + repository + "/releases/download/" + version + "/"
}

// Page is where a release says what changed.
func Page(version string) string {
	return "https://github.com/" + repository + "/releases/tag/" + version
}

// Get downloads a release to a file beside target, already checked, to take its
// place. through sees what comes, and may be nil.
func Get(ctx context.Context, want Sum, target string, through func(io.Reader, int64) io.Reader) (path string, err error) {
	if want.hex == "" {
		return "", errors.New("the signature was not checked")
	}
	// The directory comes first, so that nothing is downloaded in vain.
	f, err := os.CreateTemp(filepath.Dir(target), ".capiops-update-")
	if err != nil {
		return "", err
	}
	defer func() {
		if err = errors.Join(err, f.Close()); err != nil {
			path, err = "", errors.Join(err, os.Remove(f.Name()))
		}
	}()
	text, err := getThrough(ctx, base(want.version)+asset(), 1<<30, through)
	if err != nil {
		return "", fmt.Errorf("could not download %s: %w", want.version, err)
	}
	if got := sha256.Sum256(text); hex.EncodeToString(got[:]) != want.hex {
		return "", errors.New("the file is not the one of the release, by its SHA-256. Nothing was changed")
	}
	if _, err = f.Write(text); err != nil {
		return "", err
	}
	if err = f.Chmod(0o755); err != nil {
		return "", err
	}
	if err = f.Sync(); err != nil {
		return "", err
	}
	return f.Name(), nil
}

// Try runs a downloaded program, to know that it works here.
func Try(ctx context.Context, path, version string) error {
	out, err := exec.CommandContext(ctx, path, "version").Output()
	if err != nil {
		return fmt.Errorf("the new program does not run on this computer: %w. Nothing was changed", err)
	}
	if got := strings.TrimSpace(string(out)); got != "capiops "+version {
		return fmt.Errorf("the new program says that it is %q, and not %s. Nothing was changed", got, version)
	}
	return nil
}

func asset() string { return "capiops_" + runtime.GOOS + "_" + runtime.GOARCH }

// sum is the SHA-256 that the owner signed for this platform.
func sum(ctx context.Context, base, version string) (string, error) {
	sums, err := get(ctx, base+sumsFile, 1<<20)
	if err != nil {
		return "", fmt.Errorf("could not download %s: %w", version, err)
	}
	signed, err := get(ctx, base+signature, 1<<14)
	if err != nil {
		return "", fmt.Errorf("%s is not signed yet, so it was not installed: %w", version, err)
	}
	var key minisign.PublicKey
	if err := key.UnmarshalText([]byte(Key)); err != nil {
		return "", err
	}
	if !minisign.Verify(key, sums, signed) {
		return "", fmt.Errorf("the signature of %s is not of the key of capiops. Nothing was changed", version)
	}
	var s minisign.Signature
	if err := s.UnmarshalText(signed); err != nil {
		return "", err
	}
	if s.TrustedComment != "capiops "+version {
		return "", fmt.Errorf("the signature is of another release, %q. Nothing was changed", s.TrustedComment)
	}
	for line := range strings.Lines(string(sums)) {
		if f := strings.Fields(line); len(f) == 2 && strings.TrimPrefix(f[1], "*") == asset() {
			return strings.ToLower(f[0]), nil
		}
	}
	return "", fmt.Errorf("%s has no file for this computer (%s)", version, asset())
}

func get(ctx context.Context, address string, limit int64) ([]byte, error) {
	return getThrough(ctx, address, limit, nil)
}

// Asset brings a file of a release of this repository that is not a version of
// the program. Who asks checks what comes.
func Asset(ctx context.Context, tag, name string, limit int64) ([]byte, error) {
	return get(ctx, base(tag)+name, limit)
}

// ErrMissing is for a file that GitHub does not have.
var ErrMissing = errors.New("404 Not Found")

func getThrough(ctx context.Context, address string, limit int64, through func(io.Reader, int64) io.Reader) ([]byte, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", "capiops")
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, ErrMissing
	}
	if res.StatusCode != http.StatusOK {
		return nil, errors.New(res.Status)
	}
	body := io.Reader(res.Body)
	if through != nil {
		body = through(body, res.ContentLength)
	}
	var b bytes.Buffer
	if n, err := io.Copy(&b, io.LimitReader(body, limit+1)); err != nil || n > limit {
		return nil, errors.Join(err, errors.New("the answer did not come whole"))
	}
	return b.Bytes(), nil
}
