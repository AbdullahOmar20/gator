package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"codeberg.org/readeck/go-readability/v2"
	"github.com/AbdullahOmar20/gator/internal/database"
	"github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/google/uuid"
)

const (
	browseDateFormat    = "2006-01-02"
	browseDisplayFormat = "2006-01-02 15:04"
)

type model struct {
	markdown string
	post []string
	offset int
	width int
	height int
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	fs := flag.NewFlagSet("browse", flag.ContinueOnError)
	limit := fs.Int("limit", 2, "max posts to show")
	offset := fs.Int("offset", 0, "posts to skip")
	title := fs.String("title", "", "title contains (case-insensitive)")
	url := fs.String("url", "", "url contains (case-insensitive)")
	feed := fs.String("feed", "", "feed name contains (case-insensitive)")
	since := fs.String("since", "", "published on/after date (YYYY-MM-DD)")
	before := fs.String("before", "", "published before date (YYYY-MM-DD)")
	if err := fs.Parse(cmd.args); err != nil {
		return err
	}
	if *limit <= 0 || *offset < 0 {
		return fmt.Errorf("limit must be > 0 and offset >= 0")
	}

	sinceT, err := optionalDate(*since)
	if err != nil {
		return err
	}
	beforeT, err := optionalDate(*before)
	if err != nil {
		return err
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Title:  optionalString(*title),
		Url:    optionalString(*url),
		Feed:   optionalString(*feed),
		Since:  sinceT,
		Before: beforeT,
		Lim:    int32(*limit),
		Off:    int32(*offset),
	})
	if err != nil {
		return err
	}

	printPosts(posts)
	return nil
}

func optionalString(v string) sql.NullString {
	return sql.NullString{String: v, Valid: v != ""}
}

func optionalDate(v string) (sql.NullTime, error) {
	if v == "" {
		return sql.NullTime{}, nil
	}
	t, err := time.Parse(browseDateFormat, v)
	if err != nil {
		return sql.NullTime{}, fmt.Errorf("invalid date %q, expected format YYYY-MM-DD", v)
	}
	return sql.NullTime{Time: t, Valid: true}, nil
}

func handlerSearch(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("command expects one argument or more")
	}
	
	query := strings.Join(cmd.args, " ")

	posts, err := s.db.FuzzySearchUserPosts(context.Background(), database.FuzzySearchUserPostsParams{
		Title: query,
		UserID: user.ID,
		Off: 0,
		Lim: 3,
	})
	if err != nil {
		return err
	}

	printPosts(posts)
	return nil
}

func printPosts(posts []database.Post) {
	if len(posts) == 0 {
		fmt.Println("no posts match")
	}
	for _, p := range posts {
		published := "unknown date"
		if p.PublishedAt.Valid {
			published = p.PublishedAt.Time.Format(browseDisplayFormat)
		}
		fmt.Printf("%s\n  %s\n  %s\n  %s | %s\n\n", p.ID, p.Title, p.Url, published, p.Description.String)
	}
}

func handlerLike(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("command expects one argument")
	}

	postId, err := uuid.Parse(cmd.args[0])
	if err != nil {
		return err
	} 

	err = s.db.LikePost(context.Background(), database.LikePostParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		PostID: postId,
		UserID: user.ID,
	})

	if err != nil {
		return err
	}

	fmt.Println("liked successfuly")
	return nil
}
func handlerUnLike(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("command expects one argument")
	}

	postId, err := uuid.Parse(cmd.args[0])
	if err != nil {
		return err
	} 

	err = s.db.UnLikePost(context.Background(), database.UnLikePostParams{
		PostID: postId,
		UserID: user.ID,
	})

	if err != nil {
		return err
	}

	fmt.Println("unliked successfuly")
	return nil
}

func handlerLikedPosts(s *state, cmd command, user database.User) error {
	if len(cmd.args) > 0 {
		return fmt.Errorf("command does not expect arguments")
	}

	posts, err := s.db.GetUserLikedPosts(context.Background(), user.ID)
	if err != nil {
		return err
	}

	printPosts(posts)
	return nil	
}

func handlerBookmark(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("command expects one argument")
	}

	postId, err := uuid.Parse(cmd.args[0])
	if err != nil {
		return err
	} 

	err = s.db.AddPostToBookmarks(context.Background(), database.AddPostToBookmarksParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		PostID: postId,
		UserID: user.ID,
	})

	if err != nil {
		return err
	}

	fmt.Println("bookmarked successfuly")
	return nil
}
func handlerRemoveBookmark(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("command expects one argument")
	}

	postId, err := uuid.Parse(cmd.args[0])
	if err != nil {
		return err
	} 

	err = s.db.RemovePostFromBookmarks(context.Background(), database.RemovePostFromBookmarksParams{
		PostID: postId,
		UserID: user.ID,
	})

	if err != nil {
		return err
	}

	fmt.Println("removed from bookmarks successfuly")
	return nil
}

func handlerBookmarkedPosts(s *state, cmd command, user database.User) error {
	if len(cmd.args) > 0 {
		return fmt.Errorf("command does not expect arguments")
	}

	posts, err := s.db.GetBookmarkedPosts(context.Background(), user.ID)
	if err != nil {
		return err
	}

	printPosts(posts)
	return nil	
}

func initialModel(post database.Post) (model, error) {
	articleMarkdown, err := fetchPostMarkdown(post)
	if err != nil {
		return model{}, err
	}

	return model{
		markdown: articleMarkdown,
		offset: 0,
	}, nil
}

func fetchPostMarkdown(post database.Post) (string, error){
	client := &http.Client{}

	request, err := http.NewRequestWithContext(context.Background(), "GET", post.Url, nil)
	if err != nil {
		return "", err 
	}
	
	request.Header.Set("User-Agent", "gator")

	response, err := client.Do(request)
	if err != nil {
		return "", err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetching %s: unexpected status %s", post.Url, response.Status)
	}

	markdown, err := ConvertResponseIntoMarkdown(request.Body, response.Request.URL)
	if err != nil {
		return "", err
	}
	return cleanControlCharacters(markdown), nil
}
func ConvertResponseIntoMarkdown(body io.ReadCloser, url *url.URL) (string, error) {
	article, err := readability.FromReader(body, url)
	if err != nil {
		return "", err
	}
	articleBuilder := &strings.Builder{}
	err = article.RenderHTML(articleBuilder)
	if err != nil {
		return "", err
	}

	articleContent := articleBuilder.String()
	articleMarkdown, err := htmltomarkdown.ConvertString(articleContent)
	if err != nil {
		return "", err
	}

	return articleMarkdown, nil
}
func cleanControlCharacters(markdown string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, markdown)
}

func (m model) Init() tea.Cmd{
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.offset > 0{
				m.offset--
			}
		case "down", "j":
			m.offset++
		}
	case tea.WindowSizeMsg:
		m.height = msg.Height
		if m.width != msg.Width {
			m.width = msg.Width
			m.render()
		}
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			if m.offset > 0{
				m.offset -= 1
			}
		case tea.MouseWheelDown:
			m.offset += 1
		}
	}
	
	maxOffset := max(0, len(m.post) - m.height)
	m.offset = min(m.offset, maxOffset)
	return m, nil
}

func (m model) View() tea.View {
	post := strings.Join(m.post[m.offset: min(len(m.post), (m.offset + m.height))], "\n")
	newView := tea.NewView(post)
	newView.AltScreen = true
	newView.MouseMode = tea.MouseModeCellMotion
	return newView
}

func (m *model) render() {
	r, err := glamour.NewTermRenderer(
	glamour.WithStandardStyle("dark"),
	glamour.WithWordWrap(m.width),
	)
	if err != nil {
		m.post = []string{"failed to setup glamour rendering"}
		return
	}
	out, err := r.Render(m.markdown)
	if err != nil {
		m.post = []string{"failed to render"}
		return
	}
	m.post = strings.Split(out, "\n")
}

func handlerViewPost(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("command expects one argument")
	}

	postId, err := uuid.Parse(cmd.args[0])
	if err != nil {
		return err
	}

	post, err := s.db.GetPostById(context.Background(), postId)
	if err != nil {
		return err
	}

	m, err := initialModel(post)
	if err != nil {
		return err
	}
	p := tea.NewProgram(m)
    if _, err := p.Run(); err != nil {
        return fmt.Errorf("Alas, there's been an error: %v", err)
    }
	return nil
}
