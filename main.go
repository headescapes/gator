package main

import _ "github.com/lib/pq"

import (
    "os"
    "fmt"
    "encoding/json"
    "database/sql"
    "gator/internal/config"
    "gator/internal/database"
)

type state struct {
    Cfg *config.Config
    DB *database.Queries
}

type command struct {
    Name string
    Args []string
}

type commands struct {
    Handlers map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
    handler, ok := c.Handlers[cmd.Name]
    if !ok {
        return fmt.Errorf("Could not find command: %s", cmd.Name)
    }
    return handler(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
    if nil == c.Handlers {
        c.Handlers = make(map[string]func(*state, command) error)
    }
    c.Handlers[name] = f 
}

func main() {
    cfg, err := config.Read()
    if err != nil {
        fmt.Println(err)
    }
    cfgState := state{
        Cfg: &cfg }
     
    _, err = json.Marshal(cfg)
    if err != nil {
        fmt.Println(err)
    }
    // fmt.Printf("%s\n", data)

    cmds := commands{}
    cmds.register("login", handlerLogin)
    cmds.register("register", handlerRegister)
    cmds.register("reset", handlerReset)
    cmds.register("users", handlerUsers)
    cmds.register("agg", handlerAgg)
    cmds.register("addfeed", middlewareLoggedIn(handlerAddfeed))
    cmds.register("feeds", handlerFeeds)
    cmds.register("follow", middlewareLoggedIn(handlerFollow))    
    cmds.register("following", middlewareLoggedIn(handlerFollowing))
    cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
    cmds.register("browse", middlewareLoggedIn(handlerBrowse))

    db, err := sql.Open("postgres", cfg.DBUrl)
    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
    dbQueries := database.New(db)
    cfgState.DB = dbQueries

    if len(os.Args) < 2 {
        fmt.Println("At least two command line arguments are required.")
        os.Exit(1)
    }

    userCmd := command{
	Name: os.Args[1],
	Args: os.Args[2:],
    }

    if err := cmds.run(&cfgState, userCmd); err != nil {
        fmt.Println(err)
	os.Exit(1)
    }
}
