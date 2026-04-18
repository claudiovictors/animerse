package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/claudiovictors/animerse/src/api/anilist"
	"github.com/claudiovictors/animerse/src/api/allanime"
	"github.com/claudiovictors/animerse/src/api/jikan"
	"github.com/claudiovictors/animerse/src/api/kitsu"
	"github.com/claudiovictors/animerse/src/models"
	"github.com/claudiovictors/animerse/src/player"
	"github.com/claudiovictors/animerse/src/tui"
	"github.com/spf13/cobra"
)

// ─── Estilos ──────────────────────────────────────────────────────────────────

var (
	colorPrimary = lipgloss.Color("#C084FC")
	colorAccent  = lipgloss.Color("#F472B6")
	colorMuted   = lipgloss.Color("#6B7280")
	colorSuccess = lipgloss.Color("#34D399")
	colorWarning = lipgloss.Color("#FBBF24")
	colorInfo    = lipgloss.Color("#60A5FA")
	colorError   = lipgloss.Color("#F87171")

	styleBanner  = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)
	styleTagline = lipgloss.NewStyle().Foreground(colorAccent).Italic(true)
	styleSection = lipgloss.NewStyle().Bold(true).Foreground(colorInfo).MarginTop(1)
	styleCmd     = lipgloss.NewStyle().Foreground(colorSuccess).Bold(true)
	styleFlag    = lipgloss.NewStyle().Foreground(colorWarning)
	styleDesc    = lipgloss.NewStyle().Foreground(colorMuted)
	styleDivider = lipgloss.NewStyle().Foreground(colorMuted)
	styleExample = lipgloss.NewStyle().Foreground(lipgloss.Color("#A3A3A3")).Italic(true)
	styleVersion = lipgloss.NewStyle().Foreground(colorMuted).Italic(true)
	styleErr     = lipgloss.NewStyle().Bold(true).Foreground(colorError)
	styleSpin    = lipgloss.NewStyle().Foreground(colorPrimary).Bold(true)
)

const version = "1.0.0"

// ─── Banner ───────────────────────────────────────────────────────────────────

func banner() string {
	art := ` █████╗ ███╗   ██╗██╗███╗   ███╗███████╗██╗   ██╗███████╗██████╗ ███████╗███████╗
██╔══██╗████╗  ██║██║████╗ ████║██╔════╝██║   ██║██╔════╝██╔══██╗██╔════╝██╔════╝
███████║██╔██╗ ██║██║██╔████╔██║█████╗  ██║   ██║█████╗  ██████╔╝███████╗█████╗  
██╔══██║██║╚██╗██║██║██║╚██╔╝██║██╔══╝  ╚██╗ ██╔╝██╔══╝  ██╔══██╗╚════██║██╔══╝  
██║  ██║██║ ╚████║██║██║ ╚═╝ ██║███████╗ ╚████╔╝ ███████╗██║  ██║███████║███████╗
╚═╝  ╚═╝╚═╝  ╚═══╝╚═╝╚═╝     ╚═╝╚══════╝  ╚═══╝  ╚══════╝╚═╝  ╚═╝╚══════╝╚══════╝`
	return styleBanner.Render(art)
}

func divider() string {
	return styleDivider.Render(strings.Repeat("─", 83))
}

func helpText() string {
	cmds := []struct{ cmd, desc string }{
		{"buscar <nome>", "Busca um anime pelo nome"},
		{"episodios <nome>", "Lista os episódios de um anime"},
		{"assistir <nome>", "Abre o stream no mpv ou vlc"},
		{"baixar <nome>", "Baixa um episódio"},
		{"version", "Exibe a versão do AnimeVerse"},
	}

	flags := []struct{ flag, desc string }{
		{"--dir,   -d", "Pasta de destino para downloads"},
		{"--help,  -h", "Exibe ajuda do comando"},
	}

	examples := []string{
		`animeverse buscar "Drango Ball Z"`,
		`animeverse buscar "One Piece" --fonte anilist`,
		`animeverse episodios "Bleach"`,
		`animeverse assistir "Demon Slayer"`,
		`animeverse baixar "Naruto" --dir ~/Downloads`,
	}

	out := "\n"
	out += banner() + "\n"
	out += fmt.Sprintf("  %s   %s\n",
		styleTagline.Render("✦ Seu universo de animes direto no terminal ✦"),
		styleVersion.Render("v"+version),
	)
	out += "\n" + divider() + "\n"

	out += styleSection.Render("  COMANDOS") + "\n\n"
	for _, c := range cmds {
		out += fmt.Sprintf("%s %s\n",
			styleCmd.Render(fmt.Sprintf("  %-22s", c.cmd)),
			styleDesc.Render(c.desc),
		)
	}

	out += "\n" + styleSection.Render("  FLAGS") + "\n\n"
	for _, f := range flags {
		out += fmt.Sprintf("%s %s\n",
			styleFlag.Render(fmt.Sprintf("  %-22s", f.flag)),
			styleDesc.Render(f.desc),
		)
	}

	out += "\n" + styleSection.Render("  EXEMPLOS") + "\n\n"
	for _, e := range examples {
		out += styleExample.Render("  $ "+e) + "\n"
	}

	out += "\n" + divider() + "\n"
	out += styleDesc.Render("  Players: mpv · vlc    Downloads: yt-dlp · ffmpeg") + "\n\n"

	return out
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func printInfo(msg string) {
	prefix := lipgloss.NewStyle().Bold(true).Foreground(colorPrimary).Render("✦")
	fmt.Printf("\n  %s  %s\n\n", prefix, styleDesc.Render(msg))
}

func printError(msg string) {
	fmt.Fprintln(os.Stderr, styleErr.Render("\n  ✗ "+msg+"\n"))
}

func joinArgs(args []string) string {
	return strings.Join(args, " ")
}

// ─── Busca unificada ──────────────────────────────────────────────────────────

func buscarAnimes(nome, fonte string) ([]models.Anime, error) {
	printInfo(fmt.Sprintf("Buscando \"%s\"...", nome))

	switch strings.ToLower(fonte) {
	case "anilist":
		c := anilist.NewClient()
		return c.SearchAnime(nome, 1, 10)

	case "jikan":
		c := jikan.NewClient()
		return c.SearchAnime(nome, 1)

	case "kitsu":
		c := kitsu.NewClient()
		return c.SearchAnime(nome)

	case "allanime":
		c := allanime.NewClient()
		return c.SearchAnime(nome, 1)

	default: // "todos"
		var todos []models.Anime

		if res, err := anilist.NewClient().SearchAnime(nome, 1, 5); err == nil {
			todos = append(todos, res...)
		}
		if res, err := jikan.NewClient().SearchAnime(nome, 1); err == nil {
			if len(res) > 5 {
				res = res[:5]
			}
			todos = append(todos, res...)
		}
		if res, err := allanime.NewClient().SearchAnime(nome, 1); err == nil {
			if len(res) > 5 {
				res = res[:5]
			}
			todos = append(todos, res...)
		}

		return todos, nil
	}
}

func buscarEpisodios(anime *models.Anime) ([]models.Episode, error) {
	printInfo(fmt.Sprintf("Carregando episódios de \"%s\"...", anime.Title))

	// Jikan tem episódios pelo MALId
	if anime.MALId > 0 {
		return jikan.NewClient().GetEpisodes(anime.MALId, 1)
	}

	// Kitsu pelo ID interno
	if strings.HasPrefix(anime.ID, "kitsu:") {
		id := strings.TrimPrefix(anime.ID, "kitsu:")
		return kitsu.NewClient().GetEpisodes(id, 1)
	}

	// Fallback: gera lista pelo total de episódios conhecido
	if anime.Episodes > 0 {
		eps := make([]models.Episode, anime.Episodes)
		for i := range eps {
			eps[i] = models.Episode{
				Number: i + 1,
				Title:  fmt.Sprintf("Episódio %d", i+1),
			}
		}
		return eps, nil
	}

	return nil, fmt.Errorf("não foi possível obter os episódios de \"%s\"", anime.Title)
}

func handleAction(action string, anime *models.Anime) error {
	switch {
	case strings.Contains(action, "Episódios"):
		eps, err := buscarEpisodios(anime)
		if err != nil {
			return err
		}
		_, err = tui.RunEpisodeList(eps, anime.Title)
		return err

	case strings.Contains(action, "Stream"):
		return abrirStream(anime)

	case strings.Contains(action, "Baixar"):
		return baixarEpisodio(anime, downloadDir)

	default:
		return nil
	}
}

func abrirStream(anime *models.Anime) error {
	id := strings.TrimPrefix(anime.ID, "aa:")
	sources, err := allanime.NewClient().GetEpisodeSources(id, 1, "sub")
	if err != nil || len(sources) == 0 {
		return fmt.Errorf("nenhuma fonte de stream disponível para \"%s\"", anime.Title)
	}

	title := fmt.Sprintf("%s — Ep 01", anime.Title)
	return player.Play(sources[0], title)
}

func baixarEpisodio(anime *models.Anime, dir string) error {
	eps, err := buscarEpisodios(anime)
	if err != nil {
		return err
	}

	ep, err := tui.RunEpisodeList(eps, anime.Title)
	if err != nil || ep == nil {
		return err
	}

	src := models.StreamSource{
		URL:    ep.StreamURL,
		IsM3U8: strings.HasSuffix(ep.StreamURL, ".m3u8"),
	}

	title := fmt.Sprintf("%s - Ep %02d", anime.Title, ep.Number)
	return player.Download(src, title, dir)
}

// ─── Flags globais ────────────────────────────────────────────────────────────

var (
	fonte       string
	downloadDir string
)

// ─── Comandos ─────────────────────────────────────────────────────────────────

var rootCmd = &cobra.Command{
	Use:           "animeverse",
	Short:         "Seu universo de animes no terminal",
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println(helpText())
		return nil
	},
}

var buscarCmd = &cobra.Command{
	Use:     "buscar [nome]",
	Aliases: []string{"search", "b"},
	Short:   "Busca um anime pelo nome",
	Example: `  animeverse buscar "Naruto"
  animeverse buscar "One Piece" --fonte anilist`,
	Args:          cobra.MinimumNArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		nome := joinArgs(args)

		animes, err := buscarAnimes(nome, fonte)
		if err != nil {
			return err
		}
		if len(animes) == 0 {
			printInfo("Nenhum anime encontrado.")
			return nil
		}

		selected, err := tui.RunAnimeList(animes, fmt.Sprintf("Resultados para \"%s\"", nome))
		if err != nil || selected == nil {
			return err
		}

		action, err := tui.RunAnimeDetail(*selected)
		if err != nil || action == "" {
			return err
		}

		return handleAction(action, selected)
	},
}

var episodiosCmd = &cobra.Command{
	Use:     "episodios [nome]",
	Aliases: []string{"eps", "ep"},
	Short:   "Lista os episódios de um anime",
	Example: `  animeverse episodios "Attack on Titan"`,
	Args:          cobra.MinimumNArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		nome := joinArgs(args)

		animes, err := buscarAnimes(nome, "jikan")
		if err != nil {
			return err
		}

		selected, err := tui.RunAnimeList(animes, nome)
		if err != nil || selected == nil {
			return err
		}

		eps, err := buscarEpisodios(selected)
		if err != nil {
			return err
		}

		_, err = tui.RunEpisodeList(eps, selected.Title)
		return err
	},
}

var assistirCmd = &cobra.Command{
	Use:     "assistir [nome]",
	Aliases: []string{"watch", "play", "a"},
	Short:   "Abre o stream de um anime no player",
	Example: `  animeverse assistir "Demon Slayer"`,
	Args:          cobra.MinimumNArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		nome := joinArgs(args)

		animes, err := buscarAnimes(nome, "allanime")
		if err != nil {
			return err
		}

		selected, err := tui.RunAnimeList(animes, nome)
		if err != nil || selected == nil {
			return err
		}

		return abrirStream(selected)
	},
}

var baixarCmd = &cobra.Command{
	Use:     "baixar [nome]",
	Aliases: []string{"download", "dl"},
	Short:   "Baixa um episódio de anime",
	Example: `  animeverse baixar "Naruto" --dir ~/Downloads`,
	Args:          cobra.MinimumNArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		nome := joinArgs(args)

		animes, err := buscarAnimes(nome, "allanime")
		if err != nil {
			return err
		}

		selected, err := tui.RunAnimeList(animes, nome)
		if err != nil || selected == nil {
			return err
		}

		return baixarEpisodio(selected, downloadDir)
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Exibe a versão do AnimeVerse",
	Run: func(cmd *cobra.Command, args []string) {
		name := lipgloss.NewStyle().Bold(true).Foreground(colorPrimary).Render("AnimeVerse")
		ver := lipgloss.NewStyle().Bold(true).Foreground(colorAccent).Render("v" + version)
		fmt.Printf("\n  %s %s\n\n", name, ver)
	},
}

// ─── Init e Main ──────────────────────────────────────────────────────────────

func init() {
	rootCmd.PersistentFlags().StringVarP(&fonte, "fonte", "f", "todos",
		"Fonte: anilist | jikan | kitsu | allanime | todos")
	baixarCmd.Flags().StringVarP(&downloadDir, "dir", "d", ".",
		"Pasta de destino do download")

	rootCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		fmt.Println(helpText())
	})

	rootCmd.AddCommand(buscarCmd, episodiosCmd, assistirCmd, baixarCmd, versionCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		printError(err.Error())
		os.Exit(1)
	}
}