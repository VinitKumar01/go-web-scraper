package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/vinitkumar01/go-web-scraper/internal/database"
)

func startScraping(db *database.Queries, concurrency int, timeBetweenRequests time.Duration) {
	fmt.Printf("Scraping on %v goroutines every %v duration\n", concurrency, timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)

	// for range ticker.C will also wait for the given time for first time, but the code below will not wait when running first time but wait for next attempts
	for ; ; <-ticker.C {
		feeds, err := db.GetNextFeedsToFetch(context.Background(), int32(concurrency))
		if err != nil {
			fmt.Printf("Error fetching feeds: %v\n", err)
			continue
		}

		wg := sync.WaitGroup{}
		for _, feed := range feeds {
			wg.Add(1)
			go scrapeFeed(db, &wg, feed)
		}
		wg.Wait()
	}
}

func scrapeFeed(db *database.Queries, wg *sync.WaitGroup, feed database.Feed) {
	defer wg.Done()

	_, err := db.MarkFeedAsFetched(context.Background(), feed.ID)
	if err != nil {
		fmt.Printf("Error while marking feed as fetched: %v\n", err)
		return
	}

	rssFeed, err := urlToFeed(feed.Url)
	if err != nil {
		fmt.Printf("Error fetching feed: %v\n", err)
		return
	}

	for _, item := range rssFeed.Channel.Item {
		fmt.Printf("Found post: %v \n- On feed: %v\n", item.Title, feed.FeedName)
	}
	log.Printf("Feed '%v' collected, %v posts found\n", feed.FeedName, len(rssFeed.Channel.Item))
}
