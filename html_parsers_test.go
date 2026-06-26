package main

import "testing"

func TestGetHeadingFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{
			name:     "Prioritize H1",
			html:     "<html><body><h1>Principal Title</h1><h2>Subtitulo</h2></body></html>",
			expected: "Principal Title",
		},
		{
			name:     "Fallback to H2 if H1 doesnt exists",
			html:     "<html><body><h2>Subtitle Only</h2></body></html>",
			expected: "Subtitle Only",
		},
		{
			name:     "Return Empty",
			html:     "<html><body><p>Just a paragraph.</p></body></html>",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getHeadingFromHTML(tc.html)
			if actual != tc.expected {
				t.Errorf("%s FAILED: expected %q, got %q", tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{
			name: "Prioritize MAIN tag paragraph",
			html: `<html><body>
				<p>Outside paragraph</p>
				<main>
					<p>Main paragraph</p>
				</main>
			</body></html>`,
			expected: "Main paragraph",
		},
		{
			name:     "Fallback to the first paragraph if MAIN doesnt exists",
			html:     "<html><body><div><p>First.</p><p>Second.</p></div></body></html>",
			expected: "First.",
		},
		{
			name:     "Return empty",
			html:     "<html><body><main><div>No paragraph</div></main></body></html>",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.html)
			if actual != tc.expected {
				t.Errorf("%s FAILED: expected %q, got %q", tc.name, tc.expected, actual)
			}
		})
	}
}
