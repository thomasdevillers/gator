package main

import (
	"context"
	"errors"
	"github.com/thomasdevillers/aggregator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)
	}
}

func middlewareWithDuration(handler func(s *state, cmd command, interval string) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		if len(cmd.arguments) < 1 {
			return errors.New("Missing arguments.")
		}
		time_between_reqs := cmd.arguments[0]

		return handler(s, cmd, time_between_reqs)
	}
}
