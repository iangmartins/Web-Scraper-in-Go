package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("could not parse HTML: %w", err)
	}

	var urls []string
	doc.Find("a").Each(func(_ int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		parsedHref, err := url.Parse(href)
		if err != nil {
			return
		}

		resolvedURL := baseURL.ResolveReference(parsedHref)
		urls = append(urls, resolvedURL.String())
	})

	if urls == nil {
		return []string{}, nil
	}
	return urls, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("could not parse HTML: %w", err)
	}

	var images []string
	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if !exists {
			return
		}

		parsedSrc, err := url.Parse(src)
		if err != nil {
			return
		}

		resolvedURL := baseURL.ResolveReference(parsedSrc)
		images = append(images, resolvedURL.String())
	})

	if images == nil {
		return []string{}, nil
	}
	return images, nil
}
