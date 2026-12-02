package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"sync"
	"time"
)

type result struct {
	target  string
	latency time.Duration
	status  int
	err     error
}

func check(ctx context.Context, client *http.Client, target string, timeout time.Duration) result {
	ctx, cancel := context.WithTimeout(ctx, timeout) //each request has its own timeout.
	defer cancel()

	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return result{target: target, err: err}
	}
	resp, err := client.Do(req)
	elapsed := time.Since(start)
	if err != nil {
		return result{target: target, latency: elapsed, err: err}
	}
	resp.Body.Close()
	return result{target: target, latency: elapsed, status: resp.StatusCode}
}

// monitorOnce checks the given targets once and prints the results ONLY ONCE.
func monitorOnce(ctx context.Context, client *http.Client, targets []string, timeout time.Duration) {
	results := make(chan result)

	for _, target := range targets {
		go func(url string) {
			results <- check(ctx, client, url, timeout)

		}(target)
	}
	for range targets {
		r := <-results
		fmt.Println(r.target, r.status, r.err)
	}
}

func monitor(ctx context.Context, client *http.Client, targets []string, interval, timeout time.Duration) <-chan result {
	results := make(chan result)
	var workers sync.WaitGroup
	for _, target := range targets {
		workers.Add(1)

		//start a goroutine
		go func(target string) {
			defer workers.Done()
			for ctx.Err() == nil {
				r := check(ctx, client, target, timeout)
				if ctx.Err() != nil {
					return
				}
				select {
				// Send the result to the results channel, but also check if the context is done to avoid blocking indefinitely.
				case results <- r:
				case <-ctx.Done():
					return
				}
				select {
				case <-time.After(interval):
				case <-ctx.Done():
					return
				}
				// use sleep for accidental control + c to exit
				//time.Sleep(interval)

			}
		}(target)
	}
	go func() {
		workers.Wait()
		close(results)
	}()
	return results
}

func main() {
	interval := flag.Duration("interval", 10*time.Second, "pause between checks of the same URL")
	once := flag.Bool("once", false, "check each URL only once and exit")
	timeout := flag.Duration("timeout", 3*time.Second, "maximum time for each HTTP check")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: uptime-monitor [flags] URL [URL ...]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	if *interval <= 0 || *timeout <= 0 {
		log.Fatal("interval and timeout must be positive")
	}
	for _, target := range flag.Args() {
		u, err := url.Parse(target)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
			log.Fatalf("expected an HTTP or HTTPS URL, got %q", target)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if *once {
		monitorOnce(ctx, http.DefaultClient, flag.Args(), *timeout)
		return
	}

	// Start monitoring the targets and print results
	type counts struct {
		up    int
		total int
	}

	// stats := make(map[string]counts)

	// for r := range monitor(ctx, http.DefaultClient, flag.Args(), *interval, *timeout) {
	//     c := stats[r.target]
	//     c.total++

	//     state := "DOWN"
	//     detail := fmt.Sprintf("HTTP %d", r.status)
	//     if r.err != nil {
	//         detail = r.err.Error()
	//     } else if r.status >= 200 && r.status < 300 {
	//         state = "UP"
	//         c.up++
	//     }

	//     stats[r.target] = c
	//     pct := 100 * float64(c.up) / float64(c.total)
	//     fmt.Printf("%s  %-4s  %s  %s  %s  %d/%d (%.1f%%)\n",
	//         time.Now().Format(time.RFC3339), state, r.target,
	//         r.latency.Round(time.Millisecond), detail, c.up, c.total, pct)
	// }

	stats := make(map[string]counts)

	for r := range monitor(ctx, http.DefaultClient, flag.Args(), *interval, *timeout) {
		// state := "DOWN"
		// detail := fmt.Sprintf("HTTP %d", r.status)
		// if r.err != nil {
		// 	detail = r.err.Error()
		// } else if r.status >= 200 && r.status < 300 {
		// 	state = "UP"
		// }
		// fmt.Printf("%s  %-4s  %s  %s  %s\n", time.Now().Format(time.RFC3339), state, r.target, r.latency.Round(time.Millisecond), detail)

		c := stats[r.target]
		c.total++

		state := "DOWN"
		detail := fmt.Sprintf("HTTP %d", r.status)
		if r.err != nil {
			detail = r.err.Error()
		} else if r.status >= 200 && r.status < 300 {
			state = "UP"
			c.up++
		}

		stats[r.target] = c
		pct := 100 * float64(c.up) / float64(c.total)
		fmt.Printf("%s %-4s %s %s %s %d/%d (%.1f%%)\n",
			time.Now().Format(time.RFC3339), state, r.target,
			r.latency.Round(time.Millisecond), detail, c.up, c.total, pct)

		//c.total++
		// if state == "UP" {
		// 	c.up++
		// }
		// stats[r.target] = c
		// fmt.Printf("Stats for %s: %d/%d up\n", r.target, c.up, c.total)

	}
	fmt.Println("\nFinal Uptime Statistics:\n")
	for target, c := range stats {
		pct := 100 * float64(c.up) / float64(c.total)
		fmt.Printf("%s: %d/%d (%.1f%%)\n", target, c.up, c.total, pct)
	}

}
