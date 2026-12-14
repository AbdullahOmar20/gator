package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/AbdullahOmar20/gator/internal/database"
	"github.com/google/uuid"
)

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
		if err = scrapeFeeds(context.Background(), s, user); err != nil {
			fmt.Println(err)
		}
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
func handlerBrowse(s *state, cmd command, user database.User) error {
	limit, offset := 2, 0
	if len(cmd.args) >= 1 {
		limt, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("Bad input type. Expected a number")
		}
		if len(cmd.args) > 1 {
			offset, err = strconv.Atoi(cmd.args[1])
			if err != nil {
				return fmt.Errorf("Bad input type. Expected a number")
			}
		}
		limit = limt
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		Name: user.Name,
		Limit: int32(limit),
		Offset: int32(offset),
	})

	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("Title: %s, Description: %s, url: %s, published at: %s\n", post.Title, post.Description.String, post.Url, post.PublishedAt.Time)
	}
	return nil

}
