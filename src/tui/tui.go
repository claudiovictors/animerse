package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/claudiovictors/animerse/src/models"
)

// ─── Estilos ─────────────────────────────────────────────────────────────────

var (
	stylePrimary = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#C084FC"))

	styleSelected = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#F472B6")).
			Background(lipgloss.Color("#1E1B2E")).
			Padding(0, 1)

	styleNormal = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")).
			Padding(0, 1)

	styleScore = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FBBF24")).
			Bold(true)

	styleInfo = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B7280")).
			Italic(true)

	styleStatus = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#34D399"))

	styleSource = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#60A5FA"))

	styleHelp = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4B5563")).
			MarginTop(1)

	styleDivider = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#374151"))

	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#C084FC")).
			MarginBottom(1)

	styleAction = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#34D399")).
			Bold(true)

	styleDesc = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9CA3AF")).
			Italic(true)
)

func divider() string {
	return styleDivider.Render(strings.Repeat("─", 70))
}

// ─── Lista de Animes ─────────────────────────────────────────────────────────

type AnimeListModel struct {
	animes   []models.Anime
	cursor   int
	selected *models.Anime
	title    string
}

func NewAnimeList(animes []models.Anime, title string) AnimeListModel {
	return AnimeListModel{animes: animes, title: title}
}

func (m AnimeListModel) Init() tea.Cmd { return nil }

func (m AnimeListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.animes)-1 {
				m.cursor++
			}
		case "enter":
			if len(m.animes) > 0 {
				m.selected = &m.animes[m.cursor]
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m AnimeListModel) View() string {
	var sb strings.Builder

	sb.WriteString("\n")
	sb.WriteString(stylePrimary.Render("  🎌 AnimeVerse  ·  " + m.title))
	sb.WriteString("\n")
	sb.WriteString("  " + divider())
	sb.WriteString("\n\n")

	if len(m.animes) == 0 {
		sb.WriteString(styleInfo.Render("  Nenhum anime encontrado."))
		return sb.String()
	}

	for i, anime := range m.animes {
		cursor := "  "
		if i == m.cursor {
			cursor = "▶ "
		}

		score := ""
		if anime.Score > 0 {
			score = "  " + scoreStars(anime.Score)
		}

		eps := ""
		if anime.Episodes > 0 {
			eps = styleInfo.Render(fmt.Sprintf("  %d eps", anime.Episodes))
		}

		src := styleSource.Render(fmt.Sprintf("[%s]", anime.Source))

		line := fmt.Sprintf("%s%s%s%s  %s", cursor, anime.Title, score, eps, src)

		if i == m.cursor {
			sb.WriteString(styleSelected.Render(line))
		} else {
			sb.WriteString(styleNormal.Render(line))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n  " + divider())
	sb.WriteString(styleHelp.Render("  ↑/↓  navegar   enter  selecionar   q  sair"))
	sb.WriteString("\n")

	return sb.String()
}

func (m AnimeListModel) Selected() *models.Anime { return m.selected }

// ─── Detalhe do Anime ─────────────────────────────────────────────────────────

var menuActions = []string{
	"📺  Ver Episódios",
	"▶️   Assistir / Stream",
	"⬇️   Baixar Episódio",
	"🔙  Voltar",
}

type AnimeDetailModel struct {
	anime  models.Anime
	cursor int
	action string
}

func NewAnimeDetail(anime models.Anime) AnimeDetailModel {
	return AnimeDetailModel{anime: anime}
}

func (m AnimeDetailModel) Init() tea.Cmd { return nil }

func (m AnimeDetailModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(menuActions)-1 {
				m.cursor++
			}
		case "enter":
			m.action = menuActions[m.cursor]
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m AnimeDetailModel) View() string {
	a := m.anime
	var sb strings.Builder

	sb.WriteString("\n")
	sb.WriteString(styleTitle.Render("  🎌 " + a.Title))
	sb.WriteString("\n")
	sb.WriteString("  " + divider())
	sb.WriteString("\n\n")

	// Linha de info
	info := ""
	if a.Score > 0 {
		info += "  " + scoreStars(a.Score)
	}
	if a.Status != "" {
		info += "   " + styleStatus.Render(a.Status)
	}
	if a.Episodes > 0 {
		info += "   " + styleInfo.Render(fmt.Sprintf("%d episódios", a.Episodes))
	}
	if a.Source != "" {
		info += "   " + styleSource.Render(string(a.Source))
	}
	if info != "" {
		sb.WriteString(info + "\n\n")
	}

	// Gêneros
	if len(a.Genres) > 0 {
		sb.WriteString(styleInfo.Render("  Gêneros: "+strings.Join(a.Genres, " · ")) + "\n\n")
	}

	// Descrição
	if a.Description != "" {
		sb.WriteString(styleDesc.Render("  "+a.Description) + "\n\n")
	}

	sb.WriteString("  " + divider())
	sb.WriteString("\n\n")
	sb.WriteString(styleInfo.Render("  O que deseja fazer?") + "\n\n")

	for i, action := range menuActions {
		cursor := "  "
		if i == m.cursor {
			cursor = "▶ "
		}
		line := cursor + action
		if i == m.cursor {
			sb.WriteString(styleAction.Render("  " + line))
		} else {
			sb.WriteString(styleNormal.Render("  " + line))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n  " + divider())
	sb.WriteString(styleHelp.Render("  ↑/↓  navegar   enter  selecionar   q  sair"))
	sb.WriteString("\n")

	return sb.String()
}

func (m AnimeDetailModel) Action() string { return m.action }

// ─── Lista de Episódios ───────────────────────────────────────────────────────

type EpisodeListModel struct {
	episodes []models.Episode
	cursor   int
	selected *models.Episode
	title    string
}

func NewEpisodeList(episodes []models.Episode, title string) EpisodeListModel {
	return EpisodeListModel{episodes: episodes, title: title}
}

func (m EpisodeListModel) Init() tea.Cmd { return nil }

func (m EpisodeListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.episodes)-1 {
				m.cursor++
			}
		case "enter":
			if len(m.episodes) > 0 {
				m.selected = &m.episodes[m.cursor]
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m EpisodeListModel) View() string {
	var sb strings.Builder

	sb.WriteString("\n")
	sb.WriteString(stylePrimary.Render("  📺 Episódios  ·  " + m.title))
	sb.WriteString("\n")
	sb.WriteString("  " + divider())
	sb.WriteString("\n\n")

	if len(m.episodes) == 0 {
		sb.WriteString(styleInfo.Render("  Nenhum episódio encontrado."))
		return sb.String()
	}

	for i, ep := range m.episodes {
		cursor := "  "
		if i == m.cursor {
			cursor = "▶ "
		}

		title := ep.Title
		if title == "" {
			title = fmt.Sprintf("Episódio %d", ep.Number)
		}

		date := ""
		if ep.AirDate != "" {
			date = styleInfo.Render("  " + ep.AirDate)
		}

		dur := ""
		if ep.Duration > 0 {
			dur = styleInfo.Render(fmt.Sprintf("  %dmin", ep.Duration))
		}

		line := fmt.Sprintf("%sEp. %02d  %s%s%s", cursor, ep.Number, title, date, dur)

		if i == m.cursor {
			sb.WriteString(styleSelected.Render(line))
		} else {
			sb.WriteString(styleNormal.Render(line))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n  " + divider())
	sb.WriteString(styleHelp.Render("  ↑/↓  navegar   enter  selecionar   q  sair"))
	sb.WriteString("\n")

	return sb.String()
}

func (m EpisodeListModel) Selected() *models.Episode { return m.selected }

// ─── Funções de execução ──────────────────────────────────────────────────────

func RunAnimeList(animes []models.Anime, title string) (*models.Anime, error) {
	m := NewAnimeList(animes, title)
	p := tea.NewProgram(m, tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		return nil, err
	}
	return result.(AnimeListModel).Selected(), nil
}

func RunAnimeDetail(anime models.Anime) (string, error) {
	m := NewAnimeDetail(anime)
	p := tea.NewProgram(m, tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		return "", err
	}
	return result.(AnimeDetailModel).Action(), nil
}

func RunEpisodeList(episodes []models.Episode, title string) (*models.Episode, error) {
	m := NewEpisodeList(episodes, title)
	p := tea.NewProgram(m, tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		return nil, err
	}
	return result.(EpisodeListModel).Selected(), nil
}

// ─── Helper ───────────────────────────────────────────────────────────────────

func scoreStars(score float64) string {
	stars := ""
	full := int(score / 2)
	for i := 0; i < 5; i++ {
		if i < full {
			stars += "★"
		} else {
			stars += "☆"
		}
	}
	return styleScore.Render(fmt.Sprintf("%s %.1f", stars, score))
}