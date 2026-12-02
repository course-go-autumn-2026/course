package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"example.com/limiter-practice/internal/testclock"
	"example.com/limiter-practice/task01"
)

func main() {
	burst := flag.Int("burst", 3, "ёмкость token bucket")
	flag.Parse()
	if *burst < 1 {
		fmt.Fprintln(os.Stderr, "burst должен быть положительным")
		os.Exit(2)
	}
	clock := new(testclock.Clock)
	limiter := task01.NewLimiter(*burst, 2, clock.Now)
	const workers = 4
	var prevMS, attempts, allowed int
	for round, ms := range []int{0, 250, 500, 2500} {
		clock.Advance(time.Duration(ms-prevMS) * time.Millisecond)
		prevMS = ms
		start := make(chan struct{})
		type result struct {
			worker int
			allow  bool
		}
		results := make(chan result, workers)
		for worker := 1; worker <= workers; worker++ {
			go func() {
				<-start
				results <- result{worker, limiter.Allow()}
			}()
		}
		close(start)
		passed := 0
		for range workers {
			r := <-results
			decision := "rejected"
			if r.allow {
				passed++
				decision = "allowed"
			}
			fmt.Printf("round=%d elapsed_ms=%d worker=%d decision=%s\n", round+1, ms, r.worker, decision)
		}
		fmt.Printf("round=%d allowed=%d rejected=%d\n\n", round+1, passed, workers-passed)
		attempts += workers
		allowed += passed
	}
	fmt.Printf("attempts=%d allowed=%d rejected=%d\n", attempts, allowed, attempts-allowed)
}
