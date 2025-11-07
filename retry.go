package slumer

import (
	"math"
	"time"
)

type RetryFunc func() error
type RetryPolicy func(attempt int, delay time.Duration, timeout *time.Duration) time.Duration
type RetryOption func(*RetryConfig)

type RetryConfig struct {
	maxAttempts int
	retryPolicy RetryPolicy
	delay       time.Duration
	timeout     *time.Duration
}

func Retry(action RetryFunc, retryOptions ...RetryOption) error {
	conf := &RetryConfig{
		maxAttempts: 5,
		retryPolicy: ExponentialBackoff,
		delay:       100 * time.Millisecond,
	}

	for _, setOption := range retryOptions {
		setOption(conf)
	}

	var err error
	for i := 0; i < conf.maxAttempts; i++ {
		delay := conf.retryPolicy(i, conf.delay, conf.timeout)

		err = action()
		if err != nil {
			time.Sleep(delay)
		} else {
			break
		}
	}

	return err
}

func ExponentialBackoff(attempt int, delay time.Duration, timeout *time.Duration) time.Duration {
	res := delay * time.Duration(math.Pow(2, float64(attempt)))

	if timeout != nil && res > *timeout {
		res = *timeout
	}

	return res
}

func WithRetries(retries int) RetryOption {
	return func(rc *RetryConfig) {
		rc.maxAttempts = retries
	}
}

func WithDelay(delay time.Duration) RetryOption {
	return func(rc *RetryConfig) {
		rc.delay = delay
	}
}

func WithTimeout(timeout time.Duration) RetryOption {
	return func(rc *RetryConfig) {
		rc.timeout = &timeout
	}
}

func WithRetryPolicy(policy RetryPolicy) RetryOption {
	return func(rc *RetryConfig) {
		rc.retryPolicy = policy
	}
}
