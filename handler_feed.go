package main

import (
	"context"
	"fmt"
	"html"
	"time"

	"github.com/AbdullahOmar20/gator/internal/database"
	"github.com/google/uuid"
)

func handlerAggregate(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Command does not expect arguments")
	}

	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}

	fmt.Printf("Title: %s\nLink: %s\nDescription: %s\nItems: \n", html.UnescapeString(feed.Channel.Title), html.UnescapeString(feed.Channel.Link), html.UnescapeString(feed.Channel.Description))
	for _, item := range feed.Channel.Items {
		fmt.Printf("\tTitle: %s\n\tLink: %s\n\tDescription: %s\n", html.UnescapeString(item.Title), html.UnescapeString(item.Link), html.UnescapeString(item.Description))
	}

	return nil
}

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) < 2 || len(cmd.args) > 2{
		return fmt.Errorf("Command expect 2 arguments")
	}

	if s.cfg.CurrentUserName == ""{
		return fmt.Errorf("You have to logged in to create feed")
	}

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	feed := database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: cmd.args[0],
		Url: cmd.args[1],
		UserID: user.ID,
	}
	_, err = s.db.CreateFeed(context.Background(), feed)
	
	if err != nil {
		return err
	}
	fmt.Println("Feed created successfully")
	return nil
	
}
