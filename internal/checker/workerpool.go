package checker

import (
	"context"
	"sync"
)

func WorkerPool[T any, R any](
	ctx context.Context,
	in <-chan T,
	f func(context.Context, T) R,
	workersCount int,
) <-chan R {
	out := make(chan R)

	wg := &sync.WaitGroup{}
	wg.Add(workersCount)

	for range workersCount {
		go func() {
			defer wg.Done()
			worker(ctx, in, out, f)
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func worker[T any, R any](
	ctx context.Context,
	in <-chan T,
	out chan<- R,
	f func(context.Context, T) R,
) {
	for {
		select {
		case <-ctx.Done():
			return

		case v, ok := <-in:
			if !ok {
				return
			}

			result := f(ctx, v)

			select {
			case out <- result:
			case <-ctx.Done():
				return
			}
		}
	}
}
