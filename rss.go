package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
)

func fetchFeed(ctx context.Context, furl string) (*RSSFeed, error) {
	var read io.Reader
	req, err := http.NewRequestWithContext(ctx, "GET", furl, read)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gatorss")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("response failed: %s", err)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var encodedRss RSSFeed
	err = xml.Unmarshal(data, &encodedRss)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling: %s", err)
	}
	srss := sanitizeOutRss(&encodedRss)

	return &srss, nil
}

func sanitizeOutRss(rss *RSSFeed) RSSFeed {
	var sRss RSSFeed
	sRss.Channel.Title = html.UnescapeString(rss.Channel.Title)
	sRss.Channel.Description = html.UnescapeString(rss.Channel.Description)
	var items []RSSItem
	for _, item := range rss.Channel.Item {
		items = append(items, RSSItem{
			Title:       html.UnescapeString(item.Title),
			Description: html.UnescapeString(item.Description),
			Link:        item.Link,
			PubDate:     item.PubDate,
		})
	}
	sRss.Channel.Item = items

	return sRss
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}
