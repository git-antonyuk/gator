package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/git-antonyuk/gator/internal/config"
	"github.com/git-antonyuk/gator/internal/database"
	"github.com/google/uuid"

	_ "github.com/lib/pq"
)

type state struct {
	db     *database.Queries
	config *config.Config
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetCurrentUser(context.Background())
		if err != nil {
			return fmt.Errorf("Error get current user, %v", err)
		}
		handler(s, cmd, user)
		return nil
	}
}

func main() {
	// Config
	configuration, err := config.Read()
	if err != nil {
		fmt.Printf("Issue with config: %v\n", err)
	}

	// State
	appState := state{
		config: &configuration,
	}

	// DB Connection
	db, err := sql.Open("postgres", configuration.DBUrl)
	if err != nil {
		fmt.Printf("Issue with connecting to DB: %v\n", err)
	}
	dbQueries := database.New(db)
	appState.db = dbQueries

	// Cli commands
	cliCommands := commands{
		list: map[string]func(*state, command) error{},
	}
	cliCommands.register("login", handlerLogin)
	cliCommands.register("register", handlerRegister)
	cliCommands.register("reset", handleReset)
	cliCommands.register("users", handleUsers)
	cliCommands.register("agg", handleAgg)
	cliCommands.register("feeds", handleFeeds)
	cliCommands.register("addfeed", middlewareLoggedIn(handleAddFeed))
	cliCommands.register("follow", middlewareLoggedIn(handleFollow))
	cliCommands.register("following", middlewareLoggedIn(handleFollowing))
	cliCommands.register("unfollow", middlewareLoggedIn(handleUnFollow))

	// Cli arguments
	args := os.Args
	cliCommandName := args[1]
	cliCommandArguments := args[2:]

	currentCommand := command{
		name:      cliCommandName,
		arguments: cliCommandArguments,
	}
	if err := cliCommands.run(&appState, currentCommand); err != nil {
		fmt.Printf("Issue in running command handler: %v!\n", err)
		os.Exit(1)
	}
}

type command struct {
	name      string
	arguments []string
}

type commands struct {
	list map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	commandFn, ok := c.list[cmd.name]
	if !ok {
		return fmt.Errorf("Command '%v' handler not found", cmd.name)
	}
	if err := commandFn(s, cmd); err != nil {
		return fmt.Errorf("Issue with command '%v' handler. Error: %v", cmd.name, err)
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) error {
	_, ok := c.list[name]
	if ok {
		return fmt.Errorf("Command '%v' handler already registrated", name)
	}
	c.list[name] = f
	return nil
}

func shouldBeMoreThenNArgs(n int) {
	args := os.Args
	if len(args) <= n {
		fmt.Printf("Add at least %d arguments to command!\n", n)
		os.Exit(1)
	}
}

func handlerLogin(s *state, cmd command) error {
	shouldBeMoreThenNArgs(2)
	username := cmd.arguments[0]
	if username == "" {
		return errors.New("Error handling login, username argument is empty")
	}

	user, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return fmt.Errorf("Error get user in db, %v", err)
	}

	if err := config.WriteUserConfig(user.Name, s.config); err != nil {
		fmt.Printf("Issue write user name to config: %v\n", err)
	} else {
		currentTime := sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		}
		updatedUser := database.UpdateUserParams{
			UpdatedAt: currentTime,
			ID:        user.ID,
		}
		err = s.db.UpdateUser(context.Background(), updatedUser)
		if err != nil {
			return fmt.Errorf("Can't update user, %v", err)
		}
		fmt.Printf("User '%v' is updated\n", user.Name)
	}

	return nil
}

func handlerRegister(s *state, cmd command) error {
	shouldBeMoreThenNArgs(2)
	username := cmd.arguments[0]
	if username == "" {
		return errors.New("Error handling register, username argument is empty")
	}
	currentTime := sql.NullTime{
		Time:  time.Now(),
		Valid: true,
	}

	userParams := database.CreateUserParams{
		ID:        uuid.New(),
		Name:      username,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
	}
	user, err := s.db.CreateUser(context.Background(), userParams)

	if err != nil {
		return fmt.Errorf("Error create user in db, %v", err)
	}

	if err := config.WriteUserConfig(user.Name, s.config); err != nil {
		fmt.Printf("Issue write user name to config: %v\n", err)
	} else {
		fmt.Printf("✅ User '%v' is registered \n", user.Name)
	}

	return nil
}

func handleReset(s *state, _ command) error {
	if err := s.db.DeleteAllUsers(context.Background()); err != nil {
		return fmt.Errorf("Error delete all users, %v", err)
	}
	fmt.Println("✅ Reset done")
	return nil
}

func handleUsers(s *state, _ command) error {
	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Error get all users, %v", err)
	}

	var sb strings.Builder

	for i, user := range users {
		str := user.Name
		if i == 0 {
			str = fmt.Sprintf("%v (current)", str)
		}
		fmt.Fprintf(&sb, "* %v\n", str)
	}

	fmt.Print(sb.String())

	return nil
}

func handleFeeds(s *state, _ command) error {
	feeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("Error get user feeds, %v", err)
	}

	var sb strings.Builder
	for _, feed := range feeds {
		user, err := s.db.GetUserById(context.Background(), feed.UserID)
		if err != nil {
			return fmt.Errorf("Error get user by id, %v", err)
		}
		fmt.Fprintf(&sb, "Feed name is: %v, url: %v.\nFeed created by %v\n---------\n", feed.Name, feed.Url, user.Name)
	}
	fmt.Println(sb.String())
	return nil
}

func handleAddFeed(s *state, cmd command, user database.User) error {
	shouldBeMoreThenNArgs(3)
	feedName := cmd.arguments[0]
	feedUrl := cmd.arguments[1]
	if feedName == "" || feedUrl == "" {
		return errors.New("Error handling login, username argument is empty")
	}

	currentTime := sql.NullTime{
		Time:  time.Now(),
		Valid: true,
	}

	feedParams := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		Name:      feedName,
		Url:       feedUrl,
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		return fmt.Errorf("Error create new feed, %v", err)
	}

	feedFallow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		FeedID:    feed.ID,
		UserID:    user.ID,
	}

	_, err = s.db.CreateFeedFollow(context.Background(), feedFallow)
	if err != nil {
		return fmt.Errorf("Error following, %v", err)
	}

	fmt.Printf("✅ New feed created %v\n by %v. Subscribed on feed\n", feed.Name, user.Name)

	return nil
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

func handleAgg(s *state, cmd command) error {
	shouldBeMoreThenNArgs(2)
	url := cmd.arguments[0]
	if url == "" {
		return errors.New("Error handling aggregation, url argument is empty")
	}
	feed, err := fetchFeed(context.Background(), url)
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i, item := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(item.Title)
		feed.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}
	fmt.Println(feed)
	return err
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	client := &http.Client{}
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return &RSSFeed{}, err
	}
	req.Header.Add("User-Agent", "gator")
	resp, err := client.Do(req)
	if err != nil {
		return &RSSFeed{}, err
	}
	data, err := io.ReadAll(resp.Body)
	defer resp.Body.Close()
	if resp.StatusCode > 299 {
		var errorMessage = fmt.Sprintf("Response failed with status code: %d and\nbody: %s\n", resp.StatusCode, data)
		return &RSSFeed{}, errors.New(errorMessage)
	}
	if err != nil {
		return &RSSFeed{}, errors.New("Error in reading body")
	}

	feed := RSSFeed{}
	err = xml.Unmarshal(data, &feed)
	if err != nil {
		log.Fatal(err)
		return &RSSFeed{}, errors.New("Error with parsing json")
	}

	return &feed, nil
}

func handleFollow(s *state, cmd command, user database.User) error {
	shouldBeMoreThenNArgs(2)
	url := cmd.arguments[0]
	if url == "" {
		return errors.New("Error handling follow, url argument is empty")
	}

	currentTime := sql.NullTime{
		Time:  time.Now(),
		Valid: true,
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("Feed not found, %v", err)
	}

	feedFallow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		FeedID:    feed.ID,
		UserID:    user.ID,
	}

	feedRows, err := s.db.CreateFeedFollow(context.Background(), feedFallow)
	if err != nil {
		return fmt.Errorf("Error getting feed rows, %v", err)
	}
	fmt.Println(feedRows)
	return nil
}

func handleFollowing(s *state, _ command, user database.User) error {
	feedRows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("Error getting feed rows for user, %v", err)
	}

	if len(feedRows) == 0 {
		fmt.Printf("Current user %v don't subscribed on any feed\n", user.Name)
	} else {
		var sb strings.Builder
		fmt.Fprintf(&sb, "Current user %v, subscribed on feeds:\n", user.Name)
		for _, feed := range feedRows {
			fmt.Fprintf(&sb, "* %v\n", feed.Name)
		}
		fmt.Println(sb.String())
	}

	return nil
}

func handleUnFollow(s *state, cmd command, user database.User) error {
	shouldBeMoreThenNArgs(2)
	url := cmd.arguments[0]
	if url == "" {
		return errors.New("Error handling unfollow, url argument is empty")
	}
	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("Error get feed by url, %v", err)
	}
	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("Error unfollow, %v", err)
	}
	fmt.Printf("✅ Unfollowed feed: %v for user %v", feed.Name, user.Name)
	return nil
}
