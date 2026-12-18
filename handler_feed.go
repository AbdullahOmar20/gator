package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/AbdullahOmar20/gator/internal/database"
	"github.com/google/uuid"
)
const aggLimit = 10
const workerLimit = 5

func handlerAggregate(s *state, cmd command, user database.User) error {
	
	if len(cmd.args) != 1  {
		return fmt.Errorf("command expects one argument")
	}
	
	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}
	// defining context for closing workers
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	
	// job queue
	jobs := make(chan database.Feed, workerLimit)

	var wg sync.WaitGroup
	//define workers
	for i := 1; i <= workerLimit; i++{
		wg.Add(1)
		go func(){
			defer wg.Done()
			// worker loop
			for job := range jobs {
				// job own context, for letting worker finish job if canceled mid scrape  
				workerCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				if rowsCount, goerr := scrapeFeed(workerCtx, s, job); goerr != nil{
					fmt.Printf("feed %s: %v\n", job.Name, goerr)
				} else if rowsCount > 0 {
					fmt.Printf("fetched %d posts from feed %s\n", rowsCount, job.Name)
				}
				cancel()
			}
		}()
	}   
	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()


	feed := func() {
		err = fetchFeedIntoJobQueue(ctx, s, database.ClaimNextNFeedsParams{
					Name: user.Name,
					Limit: aggLimit,
				}, jobs)
		if err != nil && !errors.Is(err, context.Canceled) {
			fmt.Printf("error: %v\n", err)
		}
	}
	// process first batch right away
	feed()

	for {
		select{
		// Closing
		case <-ctx.Done():
			stop()
			close(jobs)
			wg.Wait()
			return nil
		case <-ticker.C:
			feed()
		}
	}
}

// feeder
func fetchFeedIntoJobQueue(ctx context.Context, s *state, feedParam database.ClaimNextNFeedsParams, jobs chan<- database.Feed) error {
	feeds, err := s.db.ClaimNextNFeeds(ctx, feedParam)
	if err != nil {
		return err
	}
	// feeder close if the fetching cancels mid batch
	for _, feed := range feeds{
		select{
		case jobs <- feed:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 || len(cmd.args) > 2{
		return fmt.Errorf("Command expect 2 arguments")
	}

	feed := database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: cmd.args[0],
		Url: cmd.args[1],
		UserID: user.ID,
	}
	_, err := s.db.CreateFeed(context.Background(), feed)
	
	if err != nil {
		return err
	}
	fmt.Println("Feed created successfully")

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: feed.ID,
	})

	if err != nil {
		return err
	}

	fmt.Printf("%s has followed %s\n", user.Name, feed.Name)

	return nil
	
}

func handlerGetAllFeeds(s *state, cmd command, _ database.User) error {
	if len(cmd.args) != 0{
		return fmt.Errorf("Command does not expect any arguments")
	}

	feeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		createdBy := ""
		if feed.CreatedBy.Valid {
			createdBy = feed.CreatedBy.String
		}
		fmt.Printf("Name: %s, Url: %s, Created by: %s\n", feed.Name, feed.Url, createdBy )
	}
	return nil
	
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 || len(cmd.args) > 1{
		return fmt.Errorf("Command expects one argument")
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: feed.ID,
	})

	if err != nil {
		return err
	}

	fmt.Printf("%s has followed %s\n", user.Name, feed.Name)

	return nil
	
}

func handlerUnFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 || len(cmd.args) > 1{
		return fmt.Errorf("Command expects one argument")
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
	})

	if err != nil {
		return err
	}

	fmt.Printf("%s has unfollowed %s\n", user.Name, feed.Name)

	return nil
	
}
func handlerFollowings(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0{
		return fmt.Errorf("Command does not expect any arguments")
	}


	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Println(feed.FeedName)
	}
	return nil
	
}

