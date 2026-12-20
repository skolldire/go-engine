// Package retryafter interprets HTTP throttling hints without scheduling retries.
package retryafter

import (
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/skolldire/go-engine/llm"
)

// State describes the provider hint. Only Immediate and Expired explicitly
// allow the caller to consider an alternative without waiting.
type State string

// Retry hint states, including distinct zero and absent values.
const (
	Missing   State = "missing"
	Invalid   State = "invalid"
	Overflow  State = "overflow"
	Immediate State = "zero"
	Expired   State = "expired"
	Pending   State = "pending"
)

type hint struct {
	state State
	cause error
}

func (h *hint) Error() string { return "retry-after: " + string(h.state) }
func (h *hint) Unwrap() error { return h.cause }

// Inspect reads concrete hints reachable through either Go Unwrap convention.
// It returns Missing without a hint, the original state for one occurrence,
// and Invalid for multiple occurrences, including repeated identical hints.
// Custom As projections do not add hints. Inspect never authorizes a retry.
func Inspect(err error) State {
	var found *hint
	var local [4]error
	stack := append(local[:0], err)
	for len(stack) > 0 {
		last := len(stack) - 1
		node := stack[last]
		stack = stack[:last]
		switch e := node.(type) { //nolint:errorlint // Count this node only, not matches in its descendants.
		case *hint:
			if found != nil {
				return Invalid
			}
			found = e
			stack = append(stack, e.cause)
		case interface{ Unwrap() []error }:
			stack = append(stack, e.Unwrap()...)
		case interface{ Unwrap() error }:
			stack = append(stack, e.Unwrap())
		}
	}
	if found == nil {
		return Missing
	}
	return found.state
}

// Throttle preserves the cause and the standard delay. Pass milliseconds
// only for protocols supporting retry-after-ms when Retry-After is absent.
func Throttle(header http.Header, milliseconds bool, now time.Time, cause error) *llm.ThrottleError {
	values := header.Values("Retry-After")
	unit := time.Second
	if len(values) == 0 && milliseconds {
		values = header.Values("Retry-After-Ms")
		unit = time.Millisecond
	}
	delay, state := parse(values, unit, now)
	return &llm.ThrottleError{RetryAfter: delay, Cause: &hint{state, cause}}
}

func parse(values []string, unit time.Duration, now time.Time) (time.Duration, State) {
	if len(values) == 0 {
		return 0, Missing
	}
	if len(values) != 1 {
		return 0, Invalid
	}
	s := strings.TrimSpace(values[0])
	if unit == time.Second {
		if date, err := http.ParseTime(s); err == nil {
			if !date.After(now) {
				return 0, Expired
			}
			if date.After(now.Add(math.MaxInt64)) {
				return math.MaxInt64, Overflow
			}
			return date.Sub(now), Pending
		}
	}
	if s == "" || strings.Trim(s, "0123456789") != "" {
		return 0, Invalid
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n > int64(math.MaxInt64/unit) {
		return math.MaxInt64, Overflow
	}
	if n == 0 {
		return 0, Immediate
	}
	return time.Duration(n) * unit, Pending
}
