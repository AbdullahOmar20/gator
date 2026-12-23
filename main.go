package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/AbdullahOmar20/gator/internal/config"
	"github.com/AbdullahOmar20/gator/internal/database"

	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("Error reading config file, %s", err)
		return
	}

	db, err := sql.Open("postgres", cfg.DbUrl)

	s := state{
		cfg: cfg,
		db: database.New(db),
	}

	commands := commands{
		commandsMap: map[string]func(*state, command) error{},
	}

	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerUsers)
	commands.register("agg", middlewareLoggedIn(handlerAggregate))
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", middlewareLoggedIn(handlerGetAllFeeds))
	commands.register("follow", middlewareLoggedIn(handlerFollow))
	commands.register("unfollow", middlewareLoggedIn(handlerUnFollow))
	commands.register("following", middlewareLoggedIn(handlerFollowings))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))
	commands.register("search", middlewareLoggedIn(handlerSearch))
	commands.register("like", middlewareLoggedIn(handlerLike))
	commands.register("unlike", middlewareLoggedIn(handlerUnLike))
	commands.register("liked-posts", middlewareLoggedIn(handlerLikedPosts))
	commands.register("bookmark", middlewareLoggedIn(handlerBookmark))
	commands.register("remove-bookmark", middlewareLoggedIn(handlerRemoveBookmark))
	commands.register("bookmarks", middlewareLoggedIn(handlerBookmarkedPosts))
	commands.register("view", middlewareLoggedIn(handlerViewPost))

	inputArgs := os.Args
	if len(inputArgs) < 2 {
		fmt.Println("Not enough arguments")
		os.Exit(1)
	}
	 
	cmd := command{
		name: inputArgs[1],
		args: inputArgs[2:],
	}


	err = commands.run(&s, cmd)
	if err != nil {
		fmt.Printf("Error running the command: %s\n", err.Error())
		os.Exit(1)
	}
}