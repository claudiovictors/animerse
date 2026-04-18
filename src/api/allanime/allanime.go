package allanime

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/claudiovictors/animerse/src/models"
)

const (
	apiURL  = "https://api.allanime.day/api"
	siteURL = "https://allanime.to"
)

type Client struct {
	http *http.Client
}

func NewClient() *Client {
	return &Client{http: &http.Client{}}
}

func (c *Client) graphqlRequest(query string, variables map[string]interface{}) (map[string]interface{}, error) {
	payload := map[string]interface{}{
		"query":     query,
		"variables": variables,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", siteURL)
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar ao AllAnime: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta: %w", err)
	}

	return result, nil
}

func (c *Client) SearchAnime(name string, page int) ([]models.Anime, error) {
	query := `
	query ($search: SearchInput, $limit: Int, $page: Int) {
		shows(search: $search, limit: $limit, page: $page) {
			edges {
				_id
				name
				englishName
				description
				availableEpisodes
				score
				genres
				thumbnail
				status
			}
		}
	}`

	variables := map[string]interface{}{
		"search": map[string]interface{}{
			"query": name,
		},
		"limit": 10,
		"page":  page,
	}

	result, err := c.graphqlRequest(query, variables)
	if err != nil {
		return nil, err
	}

	data, ok := result["data"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("resposta inválida do AllAnime")
	}

	shows, ok := data["shows"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("nenhum resultado encontrado")
	}

	edges, ok := shows["edges"].([]interface{})
	if !ok {
		return nil, nil
	}

	var animes []models.Anime
	for _, edge := range edges {
		show := edge.(map[string]interface{})
		animes = append(animes, parseShow(show))
	}

	return animes, nil
}

func (c *Client) GetEpisodeSources(showID string, episodeNum float64, subDub string) ([]models.StreamSource, error) {
	query := `
	query ($showId: String!, $translationType: VaildTranslationTypeEnumType!, $episodeString: String!) {
		episode(showId: $showId, translationType: $translationType, episodeString: $episodeString) {
			sourceUrls
		}
	}`

	variables := map[string]interface{}{
		"showId":          showID,
		"translationType": subDub,
		"episodeString":   fmt.Sprintf("%g", episodeNum),
	}

	result, err := c.graphqlRequest(query, variables)
	if err != nil {
		return nil, err
	}

	data, ok := result["data"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("sem dados de episódio")
	}

	episode, ok := data["episode"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("episódio não encontrado")
	}

	sourceURLs, ok := episode["sourceUrls"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("sem fontes disponíveis")
	}

	var sources []models.StreamSource
	for _, s := range sourceURLs {
		src, ok := s.(map[string]interface{})
		if !ok {
			continue
		}

		source := models.StreamSource{}
		if u, ok := src["sourceUrl"].(string); ok {
			source.URL = u
		}
		if p, ok := src["sourceName"].(string); ok {
			source.Provider = p
		}

		sources = append(sources, source)
	}

	return sources, nil
}

func parseShow(show map[string]interface{}) models.Anime {
	anime := models.Anime{Source: models.SourceAllAnime}

	if id, ok := show["_id"].(string); ok {
		anime.ID = "aa:" + id
	}

	if name, ok := show["englishName"].(string); ok && name != "" {
		anime.Title = name
	} else if name, ok := show["name"].(string); ok {
		anime.Title = name
	}

	if desc, ok := show["description"].(string); ok {
		if len(desc) > 280 {
			desc = desc[:280] + "..."
		}
		anime.Description = desc
	}

	if eps, ok := show["availableEpisodes"].(map[string]interface{}); ok {
		if sub, ok := eps["sub"].(float64); ok {
			anime.Episodes = int(sub)
		}
	}

	if score, ok := show["score"].(float64); ok {
		anime.Score = score
	}

	if genres, ok := show["genres"].([]interface{}); ok {
		for _, g := range genres {
			if genre, ok := g.(string); ok {
				anime.Genres = append(anime.Genres, genre)
			}
		}
	}

	if thumb, ok := show["thumbnail"].(string); ok {
		anime.CoverURL = thumb
	}

	if status, ok := show["status"].(string); ok {
		switch status {
		case "Finished":
			anime.Status = "Finalizado"
		case "Releasing":
			anime.Status = "Em exibição"
		default:
			anime.Status = status
		}
	}

	return anime
}