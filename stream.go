package main

import "context"

func Stream(ctx context.Context, chunks []string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, chunk := range chunks {
			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case out <- chunk:
			}
		}
	}()
	return out
}
