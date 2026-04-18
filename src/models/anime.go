package models

// Source representa de qual API os dados vieram
type Source string

const (
	SourceAniList  Source = "anilist"
	SourceJikan    Source = "jikan"
	SourceKitsu    Source = "kitsu"
	SourceAllAnime Source = "allanime"
)

// Anime representa um anime com dados unificados de qualquer fonte
type Anime struct {
	ID          string  // ID interno: "al:123", "mal:456", "kitsu:789", "aa:abc"
	MALId       int     // ID do MyAnimeList (usado para buscar episódios no Jikan)
	Title       string  // Título principal (inglês ou romaji)
	TitleNative string  // Título em japonês
	Description string  // Sinopse resumida
	Episodes    int     // Total de episódios (0 = desconhecido)
	Status      string  // "Em exibição", "Finalizado", "Em breve", "Cancelado"
	Score       float64 // Nota de 0 a 10
	Genres      []string
	CoverURL    string
	Source      Source
}

// Episode representa um episódio de um anime
type Episode struct {
	Number    int
	Title     string
	AirDate   string // formato "YYYY-MM-DD"
	Duration  int    // em minutos
	StreamURL string // URL do stream (preenchida pelo AllAnime)
}

// StreamSource representa uma fonte de vídeo para um episódio
type StreamSource struct {
	URL      string
	Quality  string // "480p", "720p", "1080p"
	Provider string // nome do servidor
	IsM3U8   bool   // true se for playlist HLS
}

// SearchResult agrupa resultados de busca de uma fonte
type SearchResult struct {
	Animes []Anime
	Source Source
	Total  int
}