package main

import (
	"net/url"
)

type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

func extractPageData(html, pageURL string) PageData {
	data := PageData{
		URL:            pageURL,
		Heading:        getHeadingFromHTML(html),
		FirstParagraph: getFirstParagraphFromHTML(html),
		OutgoingLinks:  []string{},
		ImageURLs:      []string{},
	}

	parsedURL, err := url.Parse(pageURL)
	if err != nil {
		return data
	}

	if links, err := getURLsFromHTML(html, parsedURL); err == nil {
		data.OutgoingLinks = links
	}

	if images, err := getImagesFromHTML(html, parsedURL); err == nil {
		data.ImageURLs = images
	}

	return data
}
