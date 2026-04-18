package jikan

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/claudiovictors/animerse/src/models"
)

const baseURL = "https://api.jikan.moe/v4"

type Client struct {
	http *http.Client
}

func NewClient() *Client {
	return &Client{http: &http.Client{}}
}

func (c *Client) get(path string) (map[string]interface{}, error) {
	resp, err := c.http.Get(baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar ao Jikan: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta: %w", err)
	}

	return result, nil
}

func (c *Client) SearchAnime(name string, page int) ([]models.Anime, error) {
	path := fmt.Sprintf("/anime?q=%s&page=%d&limit=10", url.QueryEscape(name), page)

	result, err := c.get(path)
	if err != nil {
		return nil, err
	}

	dataList, ok := result["data"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("resposta inválida do Jikan")
	}

	var animes []models.Anime
	for _, item := range dataList {
		data := item.(map[string]interface{})
		animes = append(animes, parseAnime(data))
	}

	return animes, nil
}

func (c *Client) GetEpisodes(malID, page int) ([]models.Episode, error) {
	path := fmt.Sprintf("/anime/%d/episodes?page=%d", malID, page)

	result, err := c.get(path)
	if err != nil {
		return nil, err
	}

	dataList, ok := result["data"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("nenhum episódio encontrado")
	}

	var episodes []models.Episode
	for _, item := range dataList {
		ep := item.(map[string]interface{})
		episode := models.Episode{}

		if num, ok := ep["mal_id"].(float64); ok {
			episode.Number = int(num)
		}
		if title, ok := ep["title"].(string); ok {
			episode.Title = title
		}
		if aired, ok := ep["aired"].(string); ok && len(aired) >= 10 {
			episode.AirDate = aired[:10]
		}

		episodes = append(episodes, episode)
	}

	return episodes, nil
}

func parseAnime(data map[string]interface{}) models.Anime {
	anime := models.Anime{Source: models.SourceJikan}

	if id, ok := data["mal_id"].(float64); ok {
		anime.MALId = int(id)
		anime.ID = fmt.Sprintf("mal:%d", int(id))
	}

	if titles, ok := data["titles"].([]interface{}); ok {
		for _, t := range titles {
			title := t.(map[string]interface{})
			if titleType, _ := title["type"].(string); titleType == "Default" {
				anime.Title, _ = title["title"].(string)
			}
		}
	}

	if synopsis, ok := data["synopsis"].(string); ok {
		if len(synopsis) > 280 {
			synopsis = synopsis[:280] + "..."
		}
		anime.Description = synopsis
	}

	if eps, ok := data["episodes"].(float64); ok {
		anime.Episodes = int(eps)
	}

	if status, ok := data["status"].(string); ok {
		anime.Status = status
	}

	if score, ok := data["score"].(float64); ok {
		anime.Score = score
	}

	if genres, ok := data["genres"].([]interface{}); ok {
		for _, g := range genres {
			genre := g.(map[string]interface{})
			if name, ok := genre["name"].(string); ok {
				anime.Genres = append(anime.Genres, name)
			}
		}
	}

	if images, ok := data["images"].(map[string]interface{}); ok {
		if jpg, ok := images["jpg"].(map[string]interface{}); ok {
			if large, ok := jpg["large_image_url"].(string); ok {
				anime.CoverURL = large
			}
		}
	}

	return anime
}