// Package concurrency provides high-concurrency primitives:
// a bounded worker pool, semaphore, and retry-with-backoff.
package concurrency

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"
)

// ---- Worker Pool -------------------------------------------------------

// Job is a unit of work to be executed by the pool.
type Job func(ctx context.Context) error

// WorkerPool manages a bounded set of goroutines to process jobs.
type WorkerPool struct {
	concurrency int
	jobs        chan Job
	wg          sync.WaitGroup
}

// NewWorkerPool creates a pool with the specified concurrency.
func NewWorkerPool(concurrency int) *WorkerPool {
	if concurrency < 1 {
		concurrency = 1
	}
	return &WorkerPool{
		concurrency: concurrency,
		jobs:        make(chan Job, concurrency*10),
	}
}

// Start launches the worker goroutines. Call Stop to shut them down.
func (p *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < p.concurrency; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-p.jobs:
					if !ok {
						return
					}
					_ = job(ctx)
				}
			}
		}()
	}
}

// Submit enqueues a job for execution. Blocks if the queue is full.
func (p *WorkerPool) Submit(job Job) {
	p.jobs <- job
}

// Stop drains the job queue and waits for all workers to finish.
func (p *WorkerPool) Stop() {
	close(p.jobs)
	p.wg.Wait()
}

// ---- Semaphore ---------------------------------------------------------

// Semaphore is a counting semaphore for limiting concurrent operations.
type Semaphore struct {
	ch chan struct{}
}

// NewSemaphore creates a semaphore with the given capacity.
func NewSemaphore(capacity int) *Semaphore {
	return &Semaphore{ch: make(chan struct{}, capacity)}
}

// Acquire blocks until a slot is available or ctx is cancelled.
func (s *Semaphore) Acquire(ctx context.Context) error {
	select {
	case s.ch <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Release frees a semaphore slot.
func (s *Semaphore) Release() {
	<-s.ch
}

// ---- Retry -------------------------------------------------------------

// RetryConfig holds parameters for exponential-backoff retry.
type RetryConfig struct {
	MaxAttempts int
	InitialWait time.Duration
	MaxWait     time.Duration
	Multiplier  float64
}

// DefaultRetryConfig returns sensible defaults for transactional retries.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts: 3,
		InitialWait: 50 * time.Millisecond,
		MaxWait:     2 * time.Second,
		Multiplier:  2.0,
	}
}

// ErrMaxRetriesExceeded is returned when all retry attempts are exhausted.
var ErrMaxRetriesExceeded = errors.New("max retry attempts exceeded")

// Retry executes fn with exponential backoff. fn must return nil to stop retrying.
// Retries are stopped on context cancellation.
func Retry(ctx context.Context, cfg RetryConfig, fn func() error) error {
	var lastErr error
	wait := cfg.InitialWait

	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		if lastErr = fn(); lastErr == nil {
			return nil
		}

		if attempt == cfg.MaxAttempts {
			break
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}

		wait = time.Duration(math.Min(float64(wait)*cfg.Multiplier, float64(cfg.MaxWait)))
	}

	return errors.Join(ErrMaxRetriesExceeded, lastErr)
}
