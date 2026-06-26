package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	argsWithoutProg := os.Args[1:]

	if len(argsWithoutProg) < 3 {
		fmt.Println("Usage: ./crawler <URL> <maxConcurrency> <maxPages>")
		os.Exit(1)
	}

	baseURL := argsWithoutProg[0]

	maxConcurrency, err := strconv.Atoi(argsWithoutProg[1])
	if err != nil {
		fmt.Println("Error: maxConcurrency must be an integer")
		os.Exit(1)
	}

	maxPages, err := strconv.Atoi(argsWithoutProg[2])
	if err != nil {
		fmt.Println("Error: maxPages must be an integer")
		os.Exit(1)
	}

	fmt.Printf("Starting crawl at: %s (Concurrency: %d, Max Pages: %d)\n\n", baseURL, maxConcurrency, maxPages)

	cfg, err := newConfig(baseURL, maxConcurrency, maxPages)
	if err != nil {
		fmt.Printf("Error configuring crawler: %v\n", err)
		os.Exit(1)
	}

	cfg.wg.Add(1)
	go cfg.crawlPage(baseURL)

	cfg.wg.Wait()

	fmt.Println("\nCrawl complete! Writing JSON report...")

	err = writeJSONReport(cfg.pages, "report.json")
	if err != nil {
		fmt.Printf("Error writing report: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Success! report.json generated successfully.")
}
