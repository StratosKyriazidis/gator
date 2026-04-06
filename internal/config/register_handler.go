package config

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/StratosKyriazidis/gator/internal/database"
	"github.com/google/uuid"
)

func HandlerRegister(s *State, cmd Command) error {
	if len(cmd.Args) <= 0 {
		return errors.New("Name argument required")
	}
	if _, err := s.Db.GetUser(context.Background(), cmd.Args[0]); err != nil {
		user, err := s.Db.CreateUser(context.Background(), database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      cmd.Args[0],
		})
		if err != nil {
			return err
		} else {
			err = s.Cfg.SetUser(user.Name)
			if err != nil {
				return err
			} else {
				fmt.Println("User was created successfully")
				fmt.Printf("User: %+v\n", user)
			}
		}
	} else {
		return errors.New("User already exists")
	}
	return nil
}
