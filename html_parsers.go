package main

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getHeadingFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	if h1 := doc.Find("h1").First(); h1.Length() > 0 {
		return strings.TrimSpace(h1.Text())
	}

	// Fallback para o h2
	if h2 := doc.Find("h2").First(); h2.Length() > 0 {
		return strings.TrimSpace(h2.Text())
	}

	return ""
}

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	if pInMain := doc.Find("main p").First(); pInMain.Length() > 0 {
		return strings.TrimSpace(pInMain.Text())
	}

	if pGeneral := doc.Find("p").First(); pGeneral.Length() > 0 {
		return strings.TrimSpace(pGeneral.Text())
	}

	return ""
}
