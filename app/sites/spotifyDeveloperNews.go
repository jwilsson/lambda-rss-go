package sites

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const BASE_URL = "https://developer.spotify.com"
const NAME = "Spotify Developer News"

func fetch() ([]Article, error) {
	siteUrl, _ := url.JoinPath(BASE_URL, "/community")
	doc, err := fetchSite(siteUrl)

	if err != nil {
		return nil, err
	}

	articleElements := doc.Find("section[aria-labelledby='community-posts'] li")
	articles := goquery.Map(articleElements, func(_ int, s *goquery.Selection) Article {
		titleElement := s.Find("h3")
		descriptionElement := s.Find(".encore-text-body-medium")
		dateElement := s.Find(".encore-text-body-small-bold").First()
		linkElement := s.Find("a[href^='/blog/']")

		postTitle := strings.TrimSpace(titleElement.Text())
		postDescription := strings.TrimSpace(descriptionElement.Text())
		postDate := strings.TrimSpace(strings.SplitN(dateElement.Text(), " · ", 2)[0])
		postUrl, _ := url.JoinPath(BASE_URL, linkElement.AttrOr("href", ""))

		return Article{
			Date:        toRssDateFromFormat(postDate, "F j, Y"),
			Description: postDescription,
			Link:        postUrl,
			Title:       postTitle,
		}
	})

	return articles, nil
}

func spotifyDeveloperNews() *Site {
	return &Site{
		Fetch: fetch,
		Name:  NAME,
		Url:   BASE_URL,
	}
}
