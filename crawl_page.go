package main

import (
	"fmt"
	"net/url"
)

func (cfg *config) crawlPage(rawCurrentURL string) {
	defer cfg.wg.Done()

	if cfg.hasHitPageLimit() {
		return
	}

	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
	}()

	if cfg.hasHitPageLimit() {
		return
	}

	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		return
	}

	if cfg.baseURL.Host != currentURL.Host {
		return
	}

	normalizedCurrent, err := normalizeURL(rawCurrentURL)
	if err != nil {
		return
	}

	isFirst := cfg.addPageVisit(normalizedCurrent)
	if !isFirst {
		return
	}

	fmt.Printf("crawling: %s\n", rawCurrentURL)
	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("  -> failed to fetch HTML: %v\n", err)
		return
	}

	pageData := extractPageData(html, rawCurrentURL)
	cfg.updatePageData(normalizedCurrent, pageData)

	for _, discoveredURL := range pageData.OutgoingLinks {
		cfg.wg.Add(1)
		go cfg.crawlPage(discoveredURL)
	}
}
