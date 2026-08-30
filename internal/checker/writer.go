package checker

import "context"

func Writer[T any](ctx context.Context, data []T) <-chan T {
	out := make(chan T)

	go func() {
		defer close(out)
		for _, v := range data {
			select {
			case out <- v:
			case <-ctx.Done():
				return

			}
		}
	}()

	return out
}
