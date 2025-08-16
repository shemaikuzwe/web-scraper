package main

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/shemaIkuzwe/scratch/internal/database"
)

func startScrapping(db *database.Queries, concurrency int, timeBtnRequest time.Duration) {
	log.Printf("Scraping on %v go routines  every %s  duration", concurrency, timeBtnRequest)
	ticker := time.NewTicker(timeBtnRequest)
	for ; ; <-ticker.C {
       feeds,err:= db.GetNextFeedsToFetch(context.Background(),int32(concurrency))
	   if err !=nil{
		log.Println("Error fetching feed",err)
		continue;
	   }
	   var wg sync.WaitGroup
	   for _,feed :=range feeds{
		wg.Add(1)
          go scrapeFeed(&wg,db,feed)
	   }

	   wg.Wait()
	}
}


func scrapeFeed(wg *sync.WaitGroup,db *database.Queries,feed database.Feed){
	defer wg.Done()
	_,err:= db.MarkFeedAsFetched(context.Background(),feed.ID)
     if err !=nil{
		log.Println("Error marking feed as fetched",err)
		return
	 }
	 rssFeed,err:= urlToFeed(feed.Url)
	 if err !=nil{
		log.Println("Error fetching feed",err)
		return
	 }
	 for _,item :=range rssFeed.Channel.Item{
		description :=sql.NullString{}
		if item.Description != ""{
			description.String=item.Description
			description.Valid=true
		}
		pubAt,err :=time.Parse(time.RFC1123Z,item.PubDate)
		if err !=nil{
			log.Println("Couldn't pass date",err)
			continue;
		}

		_,postError:=db.CreatePost(context.Background(),database.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Title: item.Title,
			Description: description,
			PublishedAt: pubAt,
            Url: item.Link,
			FeedID: feed.ID,
		})
		if postError!=nil{
			if strings.Contains(postError.Error(),"duplicate key"){
				continue
			}
			log.Println("Couldn't create post",postError)
			continue;
		}
	 }
	 log.Printf("Found %s collected,%v post found",feed.Name,len(rssFeed.Channel.Item))
}
