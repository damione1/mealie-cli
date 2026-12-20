package cmdutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
)

// Error kinds, each with a fixed exit code.
const (
	KindInternal = "internal"
	KindUsage    = "usage"
	KindConfig   = "config"
	KindAuth     = "auth"
	KindNotFound = "not_found"
	KindInvalid  = "invalid"
	KindServer   = "server"
	KindNetwork  = "network"
)

var exitCodes = map[string]int{
	KindInternal: 1,
	KindUsage:    2,
	KindConfig:   3,
	KindAuth:     4,
	KindNotFound: 5,
	KindInvalid:  6,
	KindServer:   7,
	KindNetwork:  8,
}

// Error is printed to stderr as {"error": {...}} and decides the exit code.
type Error struct {
	Status    int    `json:"status,omitempty"`
	Kind      string `json:"kind"`
	Message   string `json:"message"`
	Detail    any    `json:"detail,omitempty"`
	Operation string `json:"operation,omitempty"`
}

func (e *Error) Error() string { return e.Message }

// ExitCode returns the process exit code for the error kind.
func (e *Error) ExitCode() int {
	if c, ok := exitCodes[e.Kind]; ok {
		return c
	}
	return 1
}

// Usagef reports a usage error (exit 2).
func Usagef(format string, args ...any) *Error {
	return &Error{Kind: KindUsage, Message: fmt.Sprintf(format, args...)}
}

// Configf reports a configuration error (exit 3).
func Configf(format string, args ...any) *Error {
	return &Error{Kind: KindConfig, Message: fmt.Sprintf(format, args...)}
}

// Internalf reports an unexpected error (exit 1).
func Internalf(format string, args ...any) *Error {
	return &Error{Kind: KindInternal, Message: fmt.Sprintf(format, args...)}
}

// KindForStatus maps an HTTP status to an error kind.
func KindForStatus(status int) string {
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return KindAuth
	case status == http.StatusNotFound:
		return KindNotFound
	case status == http.StatusBadRequest || status == http.StatusConflict || status == http.StatusUnprocessableEntity:
		return KindInvalid
	case status >= 500:
		return KindServer
	}
	return KindInternal
}

// HTTPError builds the error for a non 2xx response. The body is passed through as detail, parsed when it is JSON.
func HTTPError(status int, body []byte) *Error {
	e := &Error{Status: status, Kind: KindForStatus(status), Message: http.StatusText(status)}
	if e.Message == "" {
		e.Message = fmt.Sprintf("HTTP %d", status)
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 {
		var v any
		if json.Unmarshal(trimmed, &v) == nil {
			e.Detail = v
		} else {
			e.Detail = string(trimmed)
		}
	}
	return e
}

// AsError converts any error to an *Error. Transport failures become network errors.
func AsError(err error) *Error {
	if err == nil {
		return nil
	}
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	var ue *url.Error
	var ne net.Error
	if errors.As(err, &ue) || errors.As(err, &ne) {
		return &Error{Kind: KindNetwork, Message: err.Error()}
	}
	return &Error{Kind: KindInternal, Message: err.Error()}
}

// ExitCode returns the exit code for any error, 0 for nil.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	return AsError(err).ExitCode()
}
