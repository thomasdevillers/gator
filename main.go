package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/thomasdevillers/aggregator/internal/config"
	"github.com/thomasdevillers/aggregator/internal/database"

	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	cmds := commands{commandMap: map[string]func(*state, command) error{}}

	currConfig := config.Read()
	state := state{cfg: &currConfig}

	db, err := sql.Open("postgres", state.cfg.DB_URL)

	state.db = database.New(db)

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerResetUsers)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", middlewareWithDuration(handlerAgg))
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFeedFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	args := os.Args

	if len(args) < 2 {
		fmt.Print("Error: Not enough args provided.\n")
		os.Exit(1)
	}

	commandName := args[1]
	arg := args[2:]

	command := command{name: commandName, arguments: arg}

	err = cmds.run(&state, command)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
