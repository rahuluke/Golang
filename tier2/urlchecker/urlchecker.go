package urlchecker

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Result struct {
	URL    string
	Status int
	Err    error
}

func CheckURLs(ctx context.Context, urls []string, workers int) []Result {
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan string, len(urls))
	results := make(chan Result, len(urls))

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range jobs {
				select {
				case <-ctx.Done():

					results <- Result{URL: url, Err: ctx.Err()}

					for range jobs {
					}
					return
				default:
				}
				results <- checkOne(ctx, url)
			}
		}()
	}

	go func() {
		for _, u := range urls {
			select {
			case jobs <- u:
			case <-ctx.Done():
				return
			}
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var all []Result
	for r := range results {
		all = append(all, r)
	}
	return all
}

func checkOne(ctx context.Context, url string) Result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Err: fmt.Errorf("building request: %w", err)}
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return Result{URL: url, Err: fmt.Errorf("request: %w", err)}
	}
	defer resp.Body.Close()

	return Result{URL: url, Status: resp.StatusCode}
}
