package main

import _ "github.com/lib/pq"

import (
    "context"
    "fmt"
    "gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
    return func(s *state, cmd command) error {
        ctx := context.Background()
        username := s.Cfg.CurrentUserName

        user, err := s.DB.GetUser(ctx, username)
        if err != nil {
            return fmt.Errorf("Error retrieving user from DB: %v", err)
        }

	return handler(s, cmd, user)
    }
}
