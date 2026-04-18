package player

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/claudiovictors/animerse/src/models"
)

// Player representa um player de vídeo suportado
type Player struct {
	Name string
	Bin  string
	Args []string
}

// players suportados em ordem de preferência
var players = []Player{
	{Name: "mpv",      Bin: "mpv",      Args: []string{"--really-quiet"}},
	{Name: "vlc",      Bin: "vlc",      Args: []string{"--play-and-exit", "--quiet"}},
	{Name: "celluloid", Bin: "celluloid", Args: []string{}},
	{Name: "totem",    Bin: "totem",    Args: []string{}},
	{Name: "smplayer", Bin: "smplayer", Args: []string{}},
	{Name: "mplayer",  Bin: "mplayer",  Args: []string{"-really-quiet"}},
	{Name: "ffplay",   Bin: "ffplay",   Args: []string{"-autoexit", "-loglevel", "quiet"}},
}

// browsers suportados em ordem de preferência
var browsers = []Player{
	{Name: "google-chrome",  Bin: "google-chrome",  Args: []string{}},
	{Name: "chromium",       Bin: "chromium",        Args: []string{}},
	{Name: "chromium-browser",Bin: "chromium-browser",Args: []string{}},
	{Name: "firefox",        Bin: "firefox",         Args: []string{}},
	{Name: "brave-browser",  Bin: "brave-browser",   Args: []string{}},
	{Name: "microsoft-edge", Bin: "microsoft-edge",  Args: []string{}},
	{Name: "opera",          Bin: "opera",           Args: []string{}},
	{Name: "vivaldi",        Bin: "vivaldi",         Args: []string{}},
}

// Windows paths para players e browsers
var windowsPaths = []Player{
	{Name: "mpv",     Bin: `C:\Program Files\mpv\mpv.exe`,                                Args: []string{"--really-quiet"}},
	{Name: "vlc",     Bin: `C:\Program Files\VideoLAN\VLC\vlc.exe`,                       Args: []string{"--play-and-exit", "--quiet"}},
	{Name: "chrome",  Bin: `C:\Program Files\Google\Chrome\Application\chrome.exe`,       Args: []string{}},
	{Name: "firefox", Bin: `C:\Program Files\Mozilla Firefox\firefox.exe`,                Args: []string{}},
	{Name: "edge",    Bin: `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,Args: []string{}},
	{Name: "brave",   Bin: `C:\Program Files\BraveSoftware\Brave-Browser\Application\brave.exe`, Args: []string{}},
}

// Play abre o stream no melhor player disponível
func Play(source models.StreamSource, title string) error {
	p := detectPlayer()
	if p != nil {
		return openWith(*p, source.URL, title)
	}

	// Fallback: tenta abrir no browser
	b := detectBrowser()
	if b != nil {
		return openInBrowser(*b, source.URL, title)
	}

	// Último recurso: xdg-open / open (Linux/macOS)
	if err := openDefault(source.URL); err == nil {
		return nil
	}

	return fmt.Errorf("nenhum player ou browser encontrado — instale o mpv, vlc ou celluloid")
}

// PlayInBrowser força abrir no browser mesmo tendo player instalado
func PlayInBrowser(url, title string) error {
	b := detectBrowser()
	if b == nil {
		return fmt.Errorf("nenhum browser encontrado")
	}
	return openInBrowser(*b, url, title)
}

func openWith(p Player, url, title string) error {
	fmt.Printf("\n  ▶  Abrindo '%s' no %s...\n\n", title, p.Name)

	args := append(p.Args, url)
	if p.Name == "mpv" {
		args = append(args, "--title="+title)
	}

	cmd := exec.Command(p.Bin, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func openInBrowser(b Player, url, title string) error {
	fmt.Printf("\n Abrindo '%s' no %s...\n\n", title, b.Name)

	args := append(b.Args, url)
	cmd := exec.Command(b.Bin, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Start() // Start (não Run) — browser abre em background
}

func openDefault(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return fmt.Errorf("sistema não suportado")
	}
	return cmd.Start()
}

// Download baixa o episódio usando yt-dlp ou ffmpeg
func Download(source models.StreamSource, title, outputDir string) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("erro ao criar pasta de destino: %w", err)
	}

	safeName := sanitizeFilename(title)
	outPath := filepath.Join(outputDir, safeName+".mp4")

	if bin, err := exec.LookPath("yt-dlp"); err == nil {
		return downloadYtDlp(bin, source.URL, outPath, title)
	}

	if bin, err := exec.LookPath("ffmpeg"); err == nil {
		return downloadFFmpeg(bin, source.URL, outPath, title)
	}

	return fmt.Errorf("nenhuma ferramenta encontrada — instale yt-dlp ou ffmpeg")
}

func downloadYtDlp(bin, url, outPath, title string) error {
	fmt.Printf("\n  ⬇  Baixando '%s'...\n", title)
	fmt.Printf("Destino: %s\n\n", outPath)

	cmd := exec.Command(bin, url, "-o", outPath, "--no-playlist", "--progress")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func downloadFFmpeg(bin, url, outPath, title string) error {
	fmt.Printf("\n  ⬇  Baixando '%s' via ffmpeg...\n", title)
	fmt.Printf("Destino: %s\n\n", outPath)

	cmd := exec.Command(bin, "-i", url, "-c", "copy", "-y", outPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// ─── Detecção ─────────────────────────────────────────────────────────────────

func detectPlayer() *Player {
	if runtime.GOOS == "windows" {
		for _, p := range windowsPaths {
			// só players (não browsers)
			if isBrowserName(p.Name) {
				continue
			}
			if _, err := os.Stat(p.Bin); err == nil {
				return &p
			}
		}
	}

	for _, p := range players {
		if path, err := exec.LookPath(p.Bin); err == nil {
			p.Bin = path
			return &p
		}
	}

	return nil
}

func detectBrowser() *Player {
	if runtime.GOOS == "windows" {
		for _, p := range windowsPaths {
			if !isBrowserName(p.Name) {
				continue
			}
			if _, err := os.Stat(p.Bin); err == nil {
				return &p
			}
		}
	}

	for _, b := range browsers {
		if path, err := exec.LookPath(b.Bin); err == nil {
			b.Bin = path
			return &b
		}
	}

	return nil
}

func isBrowserName(name string) bool {
	browserNames := []string{"chrome", "firefox", "edge", "brave", "opera", "vivaldi", "chromium"}
	for _, b := range browserNames {
		if strings.Contains(name, b) {
			return true
		}
	}
	return false
}

func sanitizeFilename(name string) string {
	r := strings.NewReplacer(
		"/", "-", "\\", "-", ":", " -",
		"*", "", "?", "", `"`, "",
		"<", "", ">", "", "|", "-",
	)
	return strings.TrimSpace(r.Replace(name))
}

// ListPlayers retorna todos os players e browsers encontrados no sistema
func ListPlayers() (found []string) {
	for _, p := range players {
		if _, err := exec.LookPath(p.Bin); err == nil {
			found = append(found, "🎬 "+p.Name)
		}
	}
	for _, b := range browsers {
		if _, err := exec.LookPath(b.Bin); err == nil {
			found = append(found, b.Name)
		}
	}
	return
}