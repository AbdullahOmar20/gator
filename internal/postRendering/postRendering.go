package postRendering

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"codeberg.org/readeck/go-readability/v2"
	"github.com/AbdullahOmar20/gator/internal/database"
	"github.com/JohannesKaufmann/html-to-markdown/v2"
)

type model struct {
	markdown string
	post []string
	offset int
	width int
	height int
}

func RenderPost(post database.Post) error {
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