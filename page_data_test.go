package main

import (
	"reflect"
	"testing"
)

func TestExtractPageData(t *testing.T) {
	tests := []struct {
		name     string
		inputURL string
		htmlBody string
		expected PageData
	}{
		{
			name:     "Full standard page",
			inputURL: "https://crawler-test.com",
			htmlBody: `<html><body>
				<h1>Test Title</h1>
				<p>This is the first paragraph.</p>
				<a href="/link1">Link 1</a>
				<img src="/image1.jpg" alt="Image 1">
			</body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "Test Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://crawler-test.com/link1"},
				ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
			},
		},
		{
			name:     "Fallback heading and paragraph priority",
			inputURL: "https://crawler-test.com",
			htmlBody: `<html><body>
				<h2>Fallback Title</h2>
				<p>Outside main</p>
				<main>
					<p>Inside main priority</p>
				</main>
			</body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "Fallback Title",
				FirstParagraph: "Inside main priority",
				OutgoingLinks:  []string{},
				ImageURLs:      []string{},
			},
		},
		{
			name:     "Empty HTML elements",
			inputURL: "https://crawler-test.com",
			htmlBody: `<html><body></body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "",
				FirstParagraph: "",
				OutgoingLinks:  []string{},
				ImageURLs:      []string{},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractPageData(tc.htmlBody, tc.inputURL)
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("%s FAILED:\nExpected: %+v\nGot:      %+v", tc.name, tc.expected, actual)
			}
		})
	}
}
