package main

import (
	"context"
	"fmt"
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