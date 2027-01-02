package app

import (
	"encoding/json"
	"errors"

	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// Error is how everybody that uses API hears that something went wrong. The code
// is for programs, and the message is for a person.
type Error struct {
	Message string
	Code    string
	// Field is the one that was wrong, of what a person filled in.
	Field string
	// Approval is the request that was made, when nothing ran because it waits.
	Approval int64
	// Uses are the places that need what somebody wanted to delete or replace.
	Uses []project.Use

	cause error
}

// In JSON it is {"error": {"code", "message"}}, as in capibox and capiflow.
type envelope struct {
	Error struct {
		Code     string        `json:"code"`
		Message  string        `json:"message"`
		Field    string        `json:"field,omitempty"`
		Approval int64         `json:"approval,omitempty"`
		Uses     []project.Use `json:"uses,omitempty"`
	} `json:"error"`
}

func (e Error) MarshalJSON() ([]byte, error) {
	var out envelope
	out.Error.Code, out.Error.Message, out.Error.Field, out.Error.Approval, out.Error.Uses = e.Code, e.Message, e.Field, e.Approval, e.Uses
	return json.Marshal(out)
}

func (e *Error) UnmarshalJSON(b []byte) error {
	var in envelope
	err := json.Unmarshal(b, &in)
	e.Code, e.Message, e.Field, e.Approval, e.Uses = in.Error.Code, in.Error.Message, in.Error.Field, in.Error.Approval, in.Error.Uses
	return err
}

func (e *Error) Error() string { return e.Message }

// Unwrap is only good in the program where it went wrong.
func (e *Error) Unwrap() error { return e.cause }

// Inside is when it is the fault of this program or of its computer, and not of
// who asked.
func (e *Error) Inside() bool {
	return e.Code == CodeInternal || e.Code == CodeUnrecorded || e.Code == CodeUnsaved
}

// CodeOf is empty for what is not an *Error.
func CodeOf(err error) string {
	if e := (*Error)(nil); errors.As(err, &e) {
		return e.Code
	}
	return ""
}

const (
	CodeInternal = "internal"
	CodeMissing  = "not_found"
	CodeConflict = "conflict"
	CodeLocked   = "vault_locked"
	CodeNoVault  = "no_vault"
	CodePassword = "wrong_password"
	// The change was made, and only its line in the audit is missing.
	CodeUnrecorded = "not_recorded"
	CodeUnsaved    = "not_saved"         // it counts until a restart
	CodeNothing    = "nothing_to_repeat" // and nothing ran
	CodeWaits      = "waits_for_approval"
	// The official modules could not be downloaded. All the rest works.
	CodeOffline    = "modules_offline"
	codeNotCentral = "not_central"
	// Something needs the secret, and uses says what.
	CodeUsed = "used"
)

// ErrorOf gives the code of what went wrong.
func ErrorOf(err error) *Error {
	e := &Error{Message: err.Error(), Code: CodeInternal, cause: err}
	var invalid InvalidError
	var waits WaitsError
	var field FieldError
	var known *Error
	var used *UsedError
	if errors.As(err, &field) {
		e.Field = field.Field
	}
	switch {
	case errors.As(err, &known):
		return known
	case errors.Is(err, ErrCompany):
		e.Code = "company_offline"
	case errors.Is(err, ErrSecond):
		e.Code = "second_step"
	case errors.Is(err, ErrSecondWrong):
		e.Code, e.Field = "wrong_code", "code"
	case errors.Is(err, ErrSecondMany):
		e.Code, e.Field = "rate_limited", "code"
	case errors.Is(err, ErrPasskey):
		e.Code = "wrong_passkey"
	case errors.Is(err, ErrSignIn):
		e.Code = "wrong_sign_in"
	case errors.Is(err, ErrCode):
		e.Code, e.Field = "wrong_code", "code"
	case errors.Is(err, store.ErrOwner):
		e.Code = "already_setup"
	case errors.Is(err, ErrRegister):
		e.Code = "needs_setup"
	case errors.Is(err, ErrBusy):
		e.Code = "busy"
	case errors.Is(err, ErrUnrecorded):
		e.Code = CodeUnrecorded
	case errors.Is(err, ErrUnsaved):
		e.Code = CodeUnsaved
	case errors.Is(err, vault.ErrLocked):
		e.Code = CodeLocked
	case errors.Is(err, vault.ErrServer), errors.Is(err, vault.ErrKey), errors.Is(err, vault.ErrAlone):
		e.Code = "vault_server"
	case errors.Is(err, vault.ErrNoVault):
		e.Code = CodeNoVault
	case errors.Is(err, vault.ErrPassword):
		e.Code = CodePassword
	case errors.Is(err, official.ErrOffline):
		e.Code = CodeOffline
	case errors.Is(err, official.ErrUntrusted):
		e.Code = "untrusted"
	case errors.As(err, &used):
		e.Code, e.Uses = CodeUsed, used.Uses
	case errors.Is(err, project.ErrConflict), errors.Is(err, store.ErrSecretChanged):
		e.Code = CodeConflict
	case errors.As(err, &waits):
		e.Code, e.Approval = CodeWaits, waits.ID
	case errors.Is(err, store.ErrDecided):
		e.Code = "decided"
	case errors.Is(err, ErrOutdated):
		e.Code = "outdated"
	case errors.Is(err, errNoSchedules), errors.Is(err, errNoApprovals):
		e.Code = codeNotCentral
	case errors.Is(err, ErrReadOnly):
		e.Code = "read_only"
	case errors.Is(err, ErrNothing):
		e.Code = CodeNothing
	case errors.Is(err, ErrDenied):
		e.Code = "forbidden"
	case errors.Is(err, vault.ErrExists), errors.Is(err, ErrTaken), errors.Is(err, store.ErrEmail), errors.Is(err, ErrKeyTaken), errors.Is(err, store.ErrScheduleTaken), errors.Is(err, ErrProjectTaken):
		e.Code = "exists"
	case errors.Is(err, store.ErrNotFound):
		e.Code = CodeMissing
	case errors.As(err, &invalid), errors.Is(err, vault.ErrShort):
		e.Code = "invalid"
	}
	return e
}
