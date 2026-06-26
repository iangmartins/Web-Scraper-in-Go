package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetURLsFromHTML(t *testing.T) {
	baseURL, _ := url.Parse("https://crawler-test.com")

	tests := []struct {
		name      string
		htmlBody  string
		expected  []string
		expectErr bool
	}{
		{
			name:     "Absolute and relative URLs",
			htmlBody: `<html><body><a href="https://crawler-test.com/about">About</a><a href="/pricing">Pricing</a></body></html>`,
			expected: []string{"https://crawler-test.com/about", "https://crawler-test.com/pricing"},
		},
		{
			name:     "Ignore anchor tags without href",
			htmlBody: `<html><body><a name="top">Top</a><a href="/docs">Docs</a></body></html>`,
			expected: []string{"https://crawler-test.com/docs"},
		},
		{
			name:     "No anchor tags found",
			htmlBody: `<html><body><p>No links here</p></body></html>`,
			expected: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getURLsFromHTML(tc.htmlBody, baseURL)
			if (err != nil) != tc.expectErr {
				t.Fatalf("unexpected error status: %v", err)
			}
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func TestGetImagesFromHTML(t *testing.T) {
	baseURL, _ := url.Parse("https://crawler-test.com")

	tests := []struct {
		name      string
		htmlBody  string
		expected  []string
		expectErr bool
	}{
		{
			name:     "Absolute and relative image sources",
			htmlBody: `<html><body><img src="https://assets.com/banner.jpg"><img src="/images/logo.png"></body></html>`,
			expected: []string{"https://assets.com/banner.jpg", "https://crawler-test.com/images/logo.png"},
		},
		{
			name:     "Handle missing src attribute",
			htmlBody: `<html><body><img alt="Broken Image"><img src="/avatar.jpg"></body></html>`,
			expected: []string{"https://crawler-test.com/avatar.jpg"},
		},
		{
			name:     "No images found",
			htmlBody: `<html><body><main></main></body></html>`,
			expected: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getImagesFromHTML(tc.htmlBody, baseURL)
			if (err != nil) != tc.expectErr {
				t.Fatalf("unexpected error status: %v", err)
			}
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("expected %v, got %v", tc.expected, actual)
			}
		})
	}
}
