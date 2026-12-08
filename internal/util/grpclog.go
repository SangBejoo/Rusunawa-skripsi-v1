package util

import (
	"context"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CodeFor maps a handler error to a gRPC code without leaking internals.
// Handlers keep the in-envelope MessageStatusResponse contract; codes only
// apply where handlers return a real gRPC error (nil-envelope paths).
func CodeFor(err error) codes.Code {
	if err == nil {
		return codes.OK
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "not found"):
		return codes.NotFound
	case strings.Contains(msg, "already"):
		return codes.AlreadyExists
	case strings.Contains(msg, "required"), strings.Contains(msg, "invalid"):
		return codes.InvalidArgument
	case strings.Contains(msg, "permission"), strings.Contains(msg, "denied"):
		return codes.PermissionDenied
	default:
		return codes.Internal
	}
}

// Error returns a status error whose message is safe for clients: the
// original error is logged server-side via onLog, never sent verbatim.
func Error(err error, onLog func(err error)) error {
	if err == nil {
		return nil
	}
	if onLog != nil {
		onLog(err)
	}
	return status.Error(CodeFor(err), httpMessage(CodeFor(err)))
}

func httpMessage(c codes.Code) string {
	switch c {
	case codes.NotFound:
		return "not found"
	case codes.AlreadyExists:
		return "already exists"
	case codes.InvalidArgument:
		return "invalid request"
	case codes.PermissionDenied:
		return "permission denied"
	default:
		return "internal error"
	}
}

func Ctx(ctx context.Context) context.Context { return ctx }
