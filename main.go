package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/StratosKyriazidis/gator/internal/config"
	"github.com/StratosKyriazidis/gator/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	cfg, _ := config.Read()
	db, err := sql.Open("postgres", cfg.DBURL)
	dbQueries := database.New(db)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	s := config.State{Db: dbQueries, Cfg: &cfg}
	commands := config.Commands{Commands: make(map[string]func(*config.State, config.Command) error)}
	commands.Register("login", config.HandlerLogin)
	commands.Register("register", config.HandlerRegister)
	commands.Register("reset", config.HandlerReset)
	commands.Register("users", config.HandlerGetUsers)
	commands.Register("agg", config.HandlerAgg)
	commands.Register("addfeed", middlewareLoggedIn(config.HandlerAddFeed))
	commands.Register("feeds", config.HandlerListFeeds)
	commands.Register("follow", middlewareLoggedIn(config.HandlerFollow))
	commands.Register("following", middlewareLoggedIn(config.HandlerListFeedFollows))
	commands.Register("unfollow", middlewareLoggedIn(config.HandlerUnfollow))
	commands.Register("browse", middlewareLoggedIn(config.HandlerBrowse))

	args := os.Args
	if len(args) < 2 {
		fmt.Println("Not enough arguments provided")
		os.Exit(1)
	}

	cmd := config.Command{Name: args[1], Args: args[2:]}
	if err := commands.Run(&s, cmd); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func middlewareLoggedIn(handler func(s *config.State, cmd config.Command, user database.User) error) func(*config.State, config.Command) error {
	return func(s *config.State, cmd config.Command) error {
		user, err := s.Db.GetUser(context.Background(), s.Cfg.CurrentUserName)
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}
}
