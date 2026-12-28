package postRendering

import (
	"context"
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
	"github.com/charmbracelet/x/ansi"
	"github.com/google/uuid"
)

const headerLines = 2
const footerLines = 1
const dublicateKeyErrorCode = "23505" 

type model struct {
	markdown string
	post []string
	title string
	date time.Time
	offset int
	width int
	height int
	db *database.Queries
	postId uuid.UUID
	userId uuid.UUID
	isPostLiked bool
	isPostBookmarked bool
	footerCommandMsg string
}

type likePostMsg struct {
	err error
}

func RenderPost(post database.GetPostWithLikesAndBookmarkDetailsRow, userId uuid.UUID, db *database.Queries) error {
	m := initialModel(post, userId, db)
	
	p := tea.NewProgram(m)
    if _, err := p.Run(); err != nil {
        return fmt.Errorf("Alas, there's been an error: %v", err)
    }
	return nil
}

func initialModel(post database.GetPostWithLikesAndBookmarkDetailsRow, userId uuid.UUID, db *database.Queries) model {
	var postDate time.Time
	if post.PublishedAt.Valid {
		postDate = post.PublishedAt.Time
	} else {
		postDate = post.CreatedAt
	}

	m := model{
		title: cleanControlCharacters(post.Title),
		date: postDate,
		offset: 0,
		userId: userId,
		db: db,
		postId: post.ID,
		isPostLiked: post.IsLiked,
		isPostBookmarked: post.IsBookmarked,
	}
	articleMarkdown, err := fetchPostMarkdown(post)
	if err != nil {
		if post.Description.Valid {
			description, err := htmltomarkdown.ConvertString(post.Description.String)
			if err != nil {
				m.markdown = "error getting the post"
			} else {
				cleanDescription := cleanControlCharacters(description)
				m.markdown = cleanDescription
			}
		} else {
			m.markdown = "error getting the post"
		}
		return m
	}

	m.markdown = articleMarkdown
	return m
}

func fetchPostMarkdown(post database.GetPostWithLikesAndBookmarkDetailsRow) (string, error){
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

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

	markdown, err := ConvertResponseIntoMarkdown(response.Body, response.Request.URL)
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

func (m model) bodyHeight() int {
	return max(0, m.height - headerLines - footerLines)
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
		case "l":
			if m.isPostLiked {
				m.footerCommandMsg = "Post is already liked"
			} else {
				return m, likePost(m.postId, m.userId, m.db)
			}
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
	case likePostMsg:
		switch {
		case msg.err != nil && strings.Contains(msg.err.Error(), dublicateKeyErrorCode):
			m.isPostLiked = true
			m.footerCommandMsg = "Post is already liked"
		case msg.err != nil:
			m.footerCommandMsg = "Error liking the post"
		default:
			m.isPostLiked = true
			m.footerCommandMsg = "Liked successfuly"
		}
	}
	
	m.offset = min(m.offset, m.maxOffset())
	return m, nil
}
func (m model) maxOffset() int {
	return max(0, len(m.post) - m.bodyHeight())	
}
func (m model) percentage() int {
	if m.maxOffset() == 0 {
		return 100
	}
	return int(m.offset * 100 / m.maxOffset())
}
func (m model) View() tea.View {
	postBodyList := m.post
	for i := len(m.post); i <= m.bodyHeight(); i++{
		postBodyList = append(postBodyList, "")
	} 
	body := strings.Join(postBodyList[m.offset: min(len(postBodyList), (m.offset + m.bodyHeight()))], "\n")
	
	var postLikedMsg, postBookmarkedMsg string
	if m.isPostLiked {
		postLikedMsg = "· ♥ ·"
	}
	if m.isPostBookmarked {
		postLikedMsg = "· ★ ·"
	}
	footer := fmt.Sprintf("%d %% · q quit · ↑↓ scroll %s %s %s", m.percentage(), postLikedMsg, postBookmarkedMsg, m.footerCommandMsg)

	title := ansi.Truncate(strings.Join(strings.Fields(m.title), " "), m.width, "...")
	
	var post string
	if m.bodyHeight() == 0 {
		post = fmt.Sprintf("%s\n%s\n%s", title, m.date.Format("2006-01-02"), footer)
	} else {
		post = fmt.Sprintf("%s\n%s\n%s\n%s", title, m.date.Format("2006-01-02"), body, footer)
	}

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

func likePost(postId, userId uuid.UUID, db *database.Queries) tea.Cmd {
	return func() tea.Msg {
		err := db.LikePost(context.Background(), database.LikePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now(),
			PostID: postId,
			UserID: userId,
		})
		return likePostMsg{err: err}
	}
}