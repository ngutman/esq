package cmd

import (
	"errors"
	"fmt"
)

type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e *ExitError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *ExitError
	if errors.As(err, &exitErr) {
		if exitErr.Code > 0 {
			return exitErr.Code
		}
	}
	return 1
}

func usagef(format string, args ...any) error {
	return &ExitError{Code: 2, Err: fmt.Errorf(format, args...)}
}

func configErr(format string, args ...any) error {
	return &ExitError{Code: 3, Err: fmt.Errorf(format, args...)}
}

func transportErr(format string, args ...any) error {
	return &ExitError{Code: 4, Err: fmt.Errorf(format, args...)}
}

func apiErr(format string, args ...any) error {
	return &ExitError{Code: 5, Err: fmt.Errorf(format, args...)}
}

func parseErr(format string, args ...any) error {
	return &ExitError{Code: 6, Err: fmt.Errorf(format, args...)}
}
