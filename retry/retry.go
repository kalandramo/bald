// Package retry provides a composable retry mechanism for transient failures.
//
// It implements configurable retry with:
//   - Exponential backoff with jitter enabled by default (full or equal jitter
//     available; pass WithJitter(NoJitter) to opt out for deterministic timing).
//   - Maximum retry count and total timeout.
//   - Custom retry predicates (decide which errors are retryable).
//   - Context-aware cancellation.
//
// The design is transport-agnostic — it works with any function that returns
// an error, making it composable with circuit breakers, rate limiters, and
// any I/O operation.
//
// Example:
//
//	r := retry.New(
//	    retry.WithMaxAttempts(5),
//	    retry.WithBackoff(retry.ExponentialBackoff{
//	        Initial: 100 * time.Millisecond,
//	        Factor:  2,
//	        Max:     5 * time.Second,
//	    }),
//	    retry.WithJitter(retry.FullJitter),
//	)
//
//	err := r.Do(ctx, func(ctx context.Context) error {
//	    return httpClient.Do(req)
//	})
package retry

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// ErrMaxAttempts indicates the retry exhausted all attempts.
var ErrMaxAttempts = errors.New("retry: max attempts exceeded")

// ErrTimeout indicates the retry exceeded the total timeout.
var ErrTimeout = errors.New("retry: total timeout exceeded")

// Retrier encapsulates retry configuration and executes operations with
// automatic retry on failure.
type Retrier struct {
	maxAttempts  int
	backoff      Backoff
	jitter       Jitter
	classifier   Classifier
	maxTotalWait time.Duration
	timer        func() time.Time // see WithClock; defaults to time.Now

	// mu serialises access to rng. The global rand.Float64 used when no
	// custom RNG is injected is already safe for concurrent use, but
	// [rand.Rand] is not, and a Retrier is meant to be shareable.
	mu  sync.Mutex
	rng *rand.Rand
}

// Doer is the minimal port for retryable operations. Depend on this
// interface instead of the concrete [Retrier] so implementations can be
// substituted (e.g. a no-op or a test double).
type Doer interface {
	// Do runs fn, retrying transient failures per the implementation's
	// policy, and returns the last error when retries are exhausted.
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// Compile-time check: *Retrier satisfies the Doer port.
var _ Doer = (*Retrier)(nil)

// Option configures the [Retrier].
type Option func(*Retrier)

// WithMaxAttempts sets the maximum number of attempts (including the first).
// Default: 3. n < 1 is a construction-time programming error and panics.
//
// Why panic instead of silently keeping the default: 0 is a value callers
// actively write to mean "do not retry". Quietly turning that into the default
// 3 attempts (+ backoff sleeps) gives the opposite of the requested behaviour
// with no signal at all. Pass 1 for a single attempt; to convert from a
// "retry count" configuration, n = retries + 1.
func WithMaxAttempts(n int) Option {
	if n < 1 {
		panic(fmt.Sprintf("retry: WithMaxAttempts(%d): max attempts counts the first try and must be >= 1 (pass 1 for no retry)", n))
	}
	return func(r *Retrier) { r.maxAttempts = n }
}

// WithBackoff sets the backoff strategy. A nil strategy is ignored, keeping
// the default.
// Default: [ExponentialBackoff] with Initial=200ms, Factor=2, Max=10s.
func WithBackoff(b Backoff) Option {
	return func(r *Retrier) {
		if b != nil {
			r.backoff = b
		}
	}
}

// WithJitter sets the jitter strategy to randomise backoff intervals and
// prevent thundering-herd effects. A nil strategy is ignored, keeping the
// default.
//
// Default: [FullJitter] — random(0, delay). This is the strategy AWS recommends
// in "Exponential Backoff and Jitter" and uses as the SDK default: it spreads
// retries across the whole backoff window and minimises total client work.
// Pass [NoJitter] only when deterministic timing is required (e.g. a test that
// asserts an exact sleep), accepting that a fleet will retry in lockstep.
func WithJitter(j Jitter) Option {
	return func(r *Retrier) {
		if j != nil {
			r.jitter = j
		}
	}
}

// WithClassifier sets the error classifier that determines which errors are
// retryable. Only errors for which the classifier returns true are retried;
// all others cause immediate failure. A nil classifier is ignored, keeping the
// default.
// Default: [RetryAny] (retry on any non-nil error).
func WithClassifier(c Classifier) Option {
	return func(r *Retrier) {
		if c != nil {
			r.classifier = c
		}
	}
}

// WithMaxTotalWait sets the maximum total wall-clock duration across all
// retry attempts (including backoff sleeps). Zero means no limit.
// Default: 0 (no limit).
func WithMaxTotalWait(d time.Duration) Option {
	return func(r *Retrier) { r.maxTotalWait = d }
}

// WithRNG sets a deterministic random source (useful for testing). When set,
// jitter calculations use this source instead of the global rand.
func WithRNG(rng *rand.Rand) Option {
	return func(r *Retrier) { r.rng = rng }
}

// WithClock injects the clock used to account elapsed time against
// [WithMaxTotalWait]. A nil clock is ignored, keeping the default.
//
// It affects the elapsed-time accounting only: the wait between attempts still
// uses a real timer. So a fake clock that advances on every read makes the
// total-wait budget expire deterministically, which is how tests exercise the
// [ErrTimeout] branch without actually sleeping. It does not, however, make the
// sleeps themselves skippable.
// Default: time.Now.
func WithClock(clock func() time.Time) Option {
	return func(r *Retrier) {
		if clock != nil {
			r.timer = clock
		}
	}
}

// New creates a [Retrier] with the given options.
func New(opts ...Option) *Retrier {
	r := &Retrier{
		maxAttempts: 3,
		backoff: ExponentialBackoff{
			Initial: 200 * time.Millisecond,
			Factor:  2,
			Max:     10 * time.Second,
		},
		jitter:     FullJitter,
		classifier: RetryAny,
		timer:      time.Now,
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// Do executes the given function with retry logic.
//
// It calls fn up to [Retrier.maxAttempts] times. Between attempts it sleeps
// for the backoff duration (with jitter applied). If ctx is cancelled or
// the total wait exceeds maxTotalWait, it returns the last error wrapped
// with [ErrTimeout] or the context error.
func (r *Retrier) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	start := r.now()

	var lastErr error
	for attempt := 0; attempt < r.maxAttempts; attempt++ {
		// Check context before each attempt.
		if err := ctx.Err(); err != nil {
			return err
		}

		lastErr = fn(ctx)
		if lastErr == nil {
			return nil
		}

		// If the error is not retryable, return immediately.
		if !r.classifier(lastErr) {
			return lastErr
		}

		// Don't sleep after the last attempt.
		if attempt == r.maxAttempts-1 {
			break
		}

		// Calculate backoff.
		wait := r.backoff.Delay(attempt)
		wait = r.jitter(wait, r.random)

		// Check total timeout.
		if r.maxTotalWait > 0 {
			elapsed := r.now().Sub(start)
			remaining := r.maxTotalWait - elapsed
			if remaining <= 0 {
				return errors.Join(ErrTimeout, lastErr)
			}
			if wait > remaining {
				wait = remaining
			}
		}

		// Sleep with context cancellation.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}

	return errors.Join(ErrMaxAttempts, lastErr)
}

// now returns the current time. Overridable via [WithClock].
func (r *Retrier) now() time.Time {
	if r.timer != nil {
		return r.timer()
	}
	return time.Now()
}

// random returns a random float64 in [0, 1).
//
// It is safe for concurrent use: an injected [rand.Rand] is not, so access to
// it is serialised by a mutex. The global rand.Float64 fallback is already
// safe.
func (r *Retrier) random() float64 {
	if r.rng != nil {
		// Deterministic mode for testing.
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.rng.Float64()
	}
	return rand.Float64()
}

// --- Backoff strategies ---

// Backoff computes the delay before the next attempt, given the current
// attempt index (0-based).
type Backoff interface {
	Delay(attempt int) time.Duration
}

// ExponentialBackoff doubles the delay after each failure.
//
//   - Initial is the delay before the 2nd attempt (attempt=0). Values <= 0 are
//     normalised to 200ms (the package default), so a struct literal that omits
//     Initial is safe — a zero base would make the whole curve collapse to a
//     zero-delay busy retry loop.
//   - Factor is the multiplier (typically 2.0). Values <= 0 are
//     normalised to 2, so a struct literal that omits Factor is safe.
//   - Max caps the delay to prevent unbounded growth.
//   - The formula is: Initial * Factor^attempt, capped at Max.
type ExponentialBackoff struct {
	Initial time.Duration
	Factor  float64
	Max     time.Duration
}

// defaultExponentialInitial 是 ExponentialBackoff 的零值 Initial 归一目标，
// 与 [New] 的默认 backoff 保持一致。
const defaultExponentialInitial = 200 * time.Millisecond

// Delay implements [Backoff].
func (b ExponentialBackoff) Delay(attempt int) time.Duration {
	factor := b.Factor
	if factor <= 0 {
		// Zero-value safety: omitting Factor in a struct literal must not
		// collapse every delay after the first to zero.
		factor = 2
	}
	initial := b.Initial
	if initial <= 0 {
		// Zero-value safety, symmetric with Factor: a zero or negative base
		// makes Initial*Factor^attempt zero (or negative) for every attempt,
		// i.e. a busy retry loop. Fall back to the package default.
		initial = defaultExponentialInitial
	}
	d := float64(initial)
	for i := 0; i < attempt; i++ {
		d *= factor
		if b.Max > 0 && time.Duration(d) > b.Max {
			return b.Max
		}
	}
	if b.Max > 0 && time.Duration(d) > b.Max {
		return b.Max
	}
	return time.Duration(d)
}

// FixedBackoff returns the same delay regardless of attempt count.
type FixedBackoff time.Duration

// Delay implements [Backoff].
func (f FixedBackoff) Delay(_ int) time.Duration {
	return time.Duration(f)
}

// LinearBackoff increases the delay linearly: Initial + Step*attempt,
// capped at Max.
//
// Initial is deliberately NOT normalised: Initial=0 with a positive Step is a
// valid curve (retry immediately, then grow linearly), unlike the exponential
// case where a zero base degenerates the whole curve. A zero Step simply makes
// this a constant Initial delay.
type LinearBackoff struct {
	Initial time.Duration
	Step    time.Duration // increment per attempt
	Max     time.Duration
}

// Delay implements [Backoff].
func (l LinearBackoff) Delay(attempt int) time.Duration {
	d := l.Initial + l.Step*time.Duration(attempt)
	if l.Max > 0 && d > l.Max {
		return l.Max
	}
	return d
}

// --- Jitter strategies ---

// Jitter randomises a backoff delay to decorrelate retry storms.
// The function receives the computed delay and a random source, and returns
// the jittered delay.
type Jitter func(delay time.Duration, rng func() float64) time.Duration

// NoJitter returns the delay unchanged.
func NoJitter(delay time.Duration, _ func() float64) time.Duration {
	return delay
}

// FullJitter returns a random value between 0 and the delay.
// This is the recommended strategy from AWS Architecture Blog
// ("Exponential Backoff and Jitter").
func FullJitter(delay time.Duration, rng func() float64) time.Duration {
	return time.Duration(float64(delay) * rng())
}

// EqualJitter returns delay/2 + random(0, delay/2).
// This reduces variance while still providing decorrelation.
func EqualJitter(delay time.Duration, rng func() float64) time.Duration {
	half := delay / 2
	return half + time.Duration(float64(half)*rng())
}

// --- Error classifiers ---

// Classifier determines whether an error is retryable.
type Classifier func(err error) bool

// RetryAny retries on any non-nil error.
func RetryAny(err error) bool { return true }

// RetryNever never retries (fail on first error).
func RetryNever(err error) bool { return false }

// RetryIf retries only if the given predicate returns true.
func RetryIf(pred func(err error) bool) Classifier {
	return pred
}
