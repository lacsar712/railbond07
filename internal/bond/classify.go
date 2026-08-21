package bond

import (
	"errors"
	"fmt"
	"strings"
)

var ErrOccupyRetryable = errors.New("railbond occupy retryable")

func WrapOccupyRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "occupy"
	}
	return fmt.Errorf("%s: %w", op, ErrOccupyRetryable)
}

// IsOccupyRetryable must unwrap wrapped notify failures so interlocking can re-queue.
// Use errors.Is rather than ==, since WrapOccupyRetryable returns a new wrapping
// error created by fmt.Errorf("%s: %w", ...). A pointer-equality check misses any
// wrapped value and would classify a retryable notify failure as terminal.
func IsOccupyRetryable(err error) bool {
	return errors.Is(err, ErrOccupyRetryable)
}

func ClassifyOccupy(err error) string {
	if err == nil {
		return "ok"
	}
	if IsOccupyRetryable(err) {
		return "retry"
	}
	return "terminal"
}
