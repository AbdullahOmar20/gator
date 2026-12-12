package main

import (
	"context"
	"fmt"

	"github.com/AbdullahOmar20/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func (*state, command) error {
	return func(s *state, cmd command) error {
		if s.cfg.CurrentUserName == ""{
			return fmt.Errorf("You have to logged in to create feed")
		}

		u, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, u)
	}
}