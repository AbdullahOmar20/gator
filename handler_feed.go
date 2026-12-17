package main

import (
	"context"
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if len(cmd.args) != 1  {
		return fmt.Errorf("Command expects one argument")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	jobs := make(chan database.Feed)

	var wg sync.WaitGroup
	for i := 1; i <= workerLimit; i++{
		wg.Add(1)
		go func(){
			defer wg.Done()
			for job := range jobs {
				if rowsCount, goerr := scrapeFeed(ctx, s, job); goerr != nil{
					fmt.Printf("feed %s: %v\n", job.Name, goerr)
				} else if rowsCount > 0 {
					fmt.Printf("fetched %d posts from feed %s\n", rowsCount, job.Name)
				}
			}
		}()
	}   
	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()
	err = fetchFeedIntoJobQueue(ctx, s, database.ClaimNextNFeedsParams{
				Name: user.Name,
				Limit: aggLimit,
			}, jobs)
	if err != nil {
		fmt.Printf("error: %v\n", err)
	}
	
	for {
		select{
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return nil
		case <-ticker.C:
			chErr := fetchFeedIntoJobQueue(ctx, s, database.ClaimNextNFeedsParams{
						Name: user.Name,
						Limit: aggLimit,
					}, jobs)
			if chErr != nil {
				fmt.Printf("error: %v\n", chErr)
			}
		}
	}
}

func fetchFeedIntoJobQueue(ctx context.Context, s *state, feedParam database.ClaimNextNFeedsParams, jobs chan<- database.Feed) error {
	feeds, err := s.db.ClaimNextNFeeds(ctx, feedParam)
	if err != nil {
		return err
	}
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

