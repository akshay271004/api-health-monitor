// api-health-monitor - Lightweight API uptime and latency monitor
package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

type Endpoint struct {
	Name    string
	URL     string
	Timeout time.Duration
}

type Result struct {
	Name       string
	URL        string
	StatusCode int
	Latency    time.Duration
	Error      error
}

func check(ep Endpoint) Result {
	client := &http.Client{Timeout: ep.Timeout}
	start := time.Now()
	resp, err := client.Get(ep.URL)
	latency := time.Since(start)
	if err != nil {
		return Result{Name: ep.Name, URL: ep.URL, Error: err, Latency: latency}
	}
	defer resp.Body.Close()
	return Result{Name: ep.Name, URL: ep.URL, StatusCode: resp.StatusCode, Latency: latency}
}

func monitorAll(endpoints []Endpoint) []Result {
	var wg sync.WaitGroup
	results := make([]Result, len(endpoints))
	for i, ep := range endpoints {
		wg.Add(1)
		go func(i int, ep Endpoint) {
			defer wg.Done()
			results[i] = check(ep)
		}(i, ep)
	}
	wg.Wait()
	return results
}

func printResults(results []Result) {
	fmt.Printf("\n🔍 API Health Monitor — %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println(string(make([]byte, 55)) + "")
	fmt.Printf("%-20s %-8s %-10s %s\n", "NAME", "STATUS", "LATENCY", "URL")
	fmt.Println(repeat("-", 70))
	for _, r := range results {
		if r.Error != nil {
			fmt.Printf("%-20s \033[31m%-8s\033[0m %-10s %s\n", r.Name, "DOWN", r.Latency.Round(time.Millisecond), r.URL)
		} else if r.StatusCode >= 200 && r.StatusCode < 300 {
			fmt.Printf("%-20s \033[32m%-8d\033[0m %-10s %s\n", r.Name, r.StatusCode, r.Latency.Round(time.Millisecond), r.URL)
		} else {
			fmt.Printf("%-20s \033[33m%-8d\033[0m %-10s %s\n", r.Name, r.StatusCode, r.Latency.Round(time.Millisecond), r.URL)
		}
	}
	fmt.Println()
}

func repeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}

func main() {
	endpoints := []Endpoint{
		{"GitHub", "https://api.github.com", 5 * time.Second},
		{"JSONPlaceholder", "https://jsonplaceholder.typicode.com/posts/1", 5 * time.Second},
		{"HTTPBin", "https://httpbin.org/get", 5 * time.Second},
		{"OpenWeather", "https://api.openweathermap.org", 5 * time.Second},
		{"Cloudflare DNS", "https://1.1.1.1", 5 * time.Second},
	}

	interval := 30 * time.Second
	if len(os.Args) > 1 && os.Args[1] == "once" {
		results := monitorAll(endpoints)
		printResults(results)
		return
	}

	fmt.Println("🚀 Starting API Health Monitor (Ctrl+C to stop)...")
	for {
		results := monitorAll(endpoints)
		printResults(results)
		time.Sleep(interval)
	}
}
