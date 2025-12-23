package main

import (
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Issue struct {
	Title        string `json:"title"`
	IssueNumber  string `json:"issue_number"`
	ChapterTitle string `json:"chapter_title"`
	ReleaseDate  string `json:"release_date"`
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run main.go <url>")
	}
	url := os.Args[1]

	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	// Extract series title
	title := doc.Find("h1.page-header__title").Text()
	title = strings.TrimSpace(title)

	// Find issues in the gallery format used by Marvel Database
	var issues []Issue

	// Look for gallery items that contain issue information
	doc.Find(".wikia-gallery-item").Each(func(i int, item *goquery.Selection) {
		// Get the caption data which contains the issue information
		img := item.Find("img.thumbimage")
		if img.Length() > 0 {
			captionData := img.AttrOr("data-caption", "")
			if captionData != "" {
				// HTML decode the caption data
				captionData = html.UnescapeString(captionData)

				// Parse the HTML caption to extract issue information
				captionDoc, err := goquery.NewDocumentFromReader(strings.NewReader(captionData))
				if err != nil {
					return
				}

				// Extract issue number from the image alt/title attribute
				imgAlt := img.AttrOr("alt", "")
				issueNumber := ""
				if strings.Contains(imgAlt, "#") {
					// Extract issue number from alt text like "Available Uncanny X-Men (Vol. 6) #4 ..."
					parts := strings.Split(imgAlt, "#")
					if len(parts) > 1 {
						issueNumber = "#" + strings.Fields(parts[1])[0]
					}
				}

				if issueNumber != "" {
					// Extract story title
					storyTitle := ""
					titleDiv := captionDoc.Find(".md-volume__issue__info__story-title")
					if titleDiv.Length() > 0 {
						storyTitle = strings.TrimSpace(titleDiv.Text())
						// Remove quotes if present
						storyTitle = strings.Trim(storyTitle, "\"")
					}

					// Extract release date
					releaseDate := ""
					dateDivs := captionDoc.Find(".md-volume__issue__info__date")
					dateDivs.Each(func(j int, dateDiv *goquery.Selection) {
						dateText := strings.TrimSpace(dateDiv.Text())
						if strings.Contains(dateText, "Release date:") {
							releaseDate = strings.TrimSpace(strings.Replace(dateText, "Release date:", "", 1))
						}
					})

					issues = append(issues, Issue{
						Title:        title,
						IssueNumber:  issueNumber,
						ChapterTitle: storyTitle,
						ReleaseDate:  releaseDate,
					})
				}
			}
		}
	})

	jsonData, err := json.MarshalIndent(issues, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(jsonData))
}
