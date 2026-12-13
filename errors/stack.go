package errors

import (
	stderrors "errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// StackError wraps an error with a stack trace and origin captured when the
// error occurred (not later inside HTTP logging middleware).
type StackError struct {
	err    error
	stack  string
	origin string
}

// Error returns the wrapped error message.
func (e *StackError) Error() string {
	if e == nil || e.err == nil {
		return ""
	}
	return e.err.Error()
}

// Unwrap returns the underlying error for errors.Is and errors.As.
func (e *StackError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}

// StackTrace returns the formatted call stack captured at the error site.
func (e *StackError) StackTrace() string {
	if e == nil {
		return ""
	}
	return e.stack
}

// Origin returns the top application/framework frame where the stack was captured.
func (e *StackError) Origin() string {
	if e == nil {
		return ""
	}
	return e.origin
}

type stackTracer interface {
	StackTrace() string
}

type stackOriginer interface {
	Origin() string
}

// WithStack wraps err with the caller's stack trace if err does not already
// carry one. Passing nil returns nil.
func WithStack(err error) error {
	return WithStackSkip(err, 1)
}

// WithStackSkip wraps err with a stack trace skipping skip additional frames
// above its caller. If err already wraps a stack trace, err is returned as-is
// so the original error origin is preserved.
func WithStackSkip(err error, skip int) error {
	if err == nil {
		return nil
	}
	var existing stackTracer
	if stderrors.As(err, &existing) && existing.StackTrace() != "" {
		return err
	}
	stack, origin := captureStack(skip + 2)
	return &StackError{
		err:    err,
		stack:  stack,
		origin: origin,
	}
}

// StackTrace extracts the captured stack trace from err, or returns "" if none.
func StackTrace(err error) string {
	if err == nil {
		return ""
	}
	var st stackTracer
	if stderrors.As(err, &st) {
		return st.StackTrace()
	}
	return ""
}

// Origin extracts the captured origin frame ("file:line (func)") from err,
// or returns "" if none.
func Origin(err error) string {
	if err == nil {
		return ""
	}
	var so stackOriginer
	if stderrors.As(err, &so) {
		return so.Origin()
	}
	return ""
}

func captureStack(skip int) (stack string, origin string) {
	const maxDepth = 32
	var pcs [maxDepth]uintptr
	n := runtime.Callers(skip+1, pcs[:])
	if n == 0 {
		return "", ""
	}
	frames := runtime.CallersFrames(pcs[:n])
	var b strings.Builder
	for {
		frame, more := frames.Next()
		if frame.Function != "" && strings.HasPrefix(frame.Function, "runtime.") {
			if !more {
				break
			}
			continue
		}
		shortFile := trimModulePath(frame.File)
		shortFunc := shortFuncName(frame.Function)
		if origin == "" && shortFile != "" {
			origin = fmt.Sprintf("%s:%d (%s)", shortFile, frame.Line, shortFunc)
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%s\n\t%s:%d", frame.Function, shortFile, frame.Line)
		if !more {
			break
		}
	}
	return b.String(), origin
}

func trimModulePath(file string) string {
	file = filepath.ToSlash(file)
	if idx := strings.LastIndex(file, "/gosaz/"); idx >= 0 {
		return file[idx+len("/gosaz/"):]
	}
	parts := strings.Split(file, "/")
	if len(parts) > 3 {
		return strings.Join(parts[len(parts)-3:], "/")
	}
	return file
}

func shortFuncName(fn string) string {
	if idx := strings.LastIndex(fn, "/"); idx >= 0 {
		fn = fn[idx+1:]
	}
	return fn
}
