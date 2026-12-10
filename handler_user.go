package main

import (
	"context"
	"fmt"
	"html"
	"time"

	"github.com/AbdullahOmar20/gator/internal/database"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) > 1 {
		return fmt.Errorf("Login expect only one argument")
	}
	if len(cmd.args) == 0 {
		return fmt.Errorf("Username is required")
	}

	_, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("User not found")
	}

	err = s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Println("Login is sccussful")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) > 1 {
		return fmt.Errorf("Login expect only one argument")
	}
	if len(cmd.args) == 0 {
		return fmt.Errorf("Username is required")
	}

	_, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err == nil {
		return fmt.Errorf("User already exists")
	}

	user := database.CreateUserParams{
		ID: uuid.New(),
		Name: cmd.args[0],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_, err = s.db.CreateUser(context.Background(), user)
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Println("Registeration is sccussful")
	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) >= 1 {
		return fmt.Errorf("Reset expect no arguments")
	}

	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return err
	}

	err = s.cfg.SetUser("")
	if err != nil {
		return err
	}

	fmt.Println("Database has been rested successfully")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	if len(cmd.args) >= 1 {
		return fmt.Errorf("users command expects no arguments")
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("User not found")
	}

	for _, user := range users {
		printedName := user.Name
		if user.Name == s.cfg.CurrentUserName {
			printedName = fmt.Sprintf("%s (current)", printedName)
		}

		fmt.Println(printedName)
	}
	return nil
}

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