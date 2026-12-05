package api

import (
	"context"
	"errors"
	"io"
	"iter"
	"net"
	"net/http"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/openai/openai-go/v3"

	"tusev3/internal/entities"
)

const (
	maxAttempts = 4
	firstDelay  = time.Second
)

type retrying struct{ Client }

func (r retrying) Stream(ctx context.Context, req entities.Request) iter.Seq2[entities.Event, error] {
	return func(yield func(entities.Event, error) bool) {
		delay := firstDelay
		for attempt := 1; ; attempt++ {
			var held *entities.TurnDone
			var failed error
			started := false
			for ev, err := range r.Client.Stream(ctx, req) {
				if err != nil {
					failed = err
					break
				}
				if done, ok := ev.(entities.TurnDone); ok && !started {
					held = &done
					continue
				}
				started = true
				if !yield(ev, nil) {
					return
				}
			}
			if failed != nil && !started && attempt < maxAttempts && retryable(failed) && sleep(ctx, delay) {
				delay *= 2
				continue
			}
			if held != nil && !yield(*held, nil) {
				return
			}
			if failed != nil {
				yield(nil, failed)
			}
			return
		}
	}
}

func retryable(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if e, ok := errors.AsType[*openai.Error](err); ok {
		return retryableStatus(e.StatusCode)
	}
	if e, ok := errors.AsType[*anthropic.Error](err); ok {
		return retryableStatus(e.StatusCode)
	}
	_, isNet := errors.AsType[net.Error](err)
	return isNet || errors.Is(err, io.ErrUnexpectedEOF)
}

func retryableStatus(code int) bool {
	return code == http.StatusTooManyRequests || code >= http.StatusInternalServerError
}

func sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-time.After(d):
		return true
	case <-ctx.Done():
		return false
	}
}
