package main

import (
	"context"
	"encoding/xml"
	// "fmt"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title    string `xml:"title"`
		AtomLink struct {
			Href string `xml:"href,attr"`
		} `xml:"http://www.w3.org/2005/Atom link"`
		Link        string        `xml:"link"`
		Description string        `xml:"description"`
		Items       []RSSFeedItem `xml:"item"`
	} `xml:"channel"`
}

type RSSFeedItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, url string) (*RSSFeed, error) {
	client := &http.Client{}

	request, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	request.Header.Set("User-Agent", "gator")
	request.Header.Set("Content-Type", "text/xml")

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}

	// response, err := http.Get(url)
	// if err != nil {
	// 	return nil, err
	// }
	defer response.Body.Close()

	responseBytes, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	// fmt.Println(string(responseBytes) + url)

	feed := &RSSFeed{}
	err = xml.Unmarshal(responseBytes, feed)
	if err != nil {
		return nil, err
	}

	return feed, nil

}
