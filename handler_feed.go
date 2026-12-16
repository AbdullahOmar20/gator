package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/AbdullahOmar20/gator/internal/database"
	"github.com/google/uuid"
)
const aggLimit = 5

func handlerAggregate(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1  {
		return fmt.Errorf("Command expects one argument")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		feeds, err := s.db.ClaimNextNFeeds(context.Background(), database.ClaimNextNFeedsParams{
			Name: user.Name,
			Limit: aggLimit,
		})
		if err != nil {
			fmt.Printf("error: %v\n", err)
			continue
		}
		var wg sync.WaitGroup
		for _, feed := range feeds{
			wg.Add(1)
			go func(){
				defer wg.Done()
				if rowsCount, goerr := scrapeFeed(context.Background(), s, feed); goerr != nil{
					fmt.Printf("feed %s: %v\n", feed.Name, goerr)
				} else if rowsCount > 0 {
					fmt.Printf("fetched %d posts from feed %s\n", rowsCount, feed.Name)
				}
			}()
		}
		wg.Wait()

	}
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

