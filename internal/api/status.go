package api

import "net/http"

// statuses are the ones of HTTP for the codes of app.Error.
var statuses = map[string]int{
	"invalid":            http.StatusBadRequest,
	"unauthorized":       http.StatusUnauthorized,
	"wrong_sign_in":      http.StatusUnauthorized,
	"second_step":        http.StatusUnauthorized,
	"wrong_passkey":      http.StatusUnauthorized,
	"csrf":               http.StatusForbidden,
	"forbidden":          http.StatusForbidden,
	"insecure":           http.StatusForbidden,
	"read_only":          http.StatusForbidden,
	"wrong_code":         http.StatusForbidden,
	"wrong_password":     http.StatusForbidden,
	"not_found":          http.StatusNotFound,
	"already_setup":      http.StatusConflict,
	"conflict":           http.StatusConflict,
	"decided":            http.StatusConflict,
	"exists":             http.StatusConflict,
	"needs_setup":        http.StatusConflict,
	"no_vault":           http.StatusConflict,
	"not_central":        http.StatusConflict,
	"nothing_to_repeat":  http.StatusConflict,
	"outdated":           http.StatusConflict,
	"untrusted":          http.StatusConflict,
	"used":               http.StatusConflict,
	"vault_server":       http.StatusConflict,
	"waits_for_approval": http.StatusConflict,
	"vault_locked":       http.StatusLocked,
	"rate_limited":       http.StatusTooManyRequests,
	"company_offline":    http.StatusBadGateway,
	"modules_offline":    http.StatusBadGateway,
	"busy":               http.StatusServiceUnavailable,
}

// statusOf is for a code. One that is not in the list is of a defect.
func statusOf(code string) int {
	if s, ok := statuses[code]; ok {
		return s
	}
	return http.StatusInternalServerError
}
