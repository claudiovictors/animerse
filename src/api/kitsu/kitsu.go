package kitsu

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/claudiovictors/animerse/src/models"
)

const baseURL = "https://kitsu.io/api/edge"

type Client struct {
	http *http.Client
}

func NewClient() *Client {
	return &Client{http: &http.Client{}}
}

func (c *Client) get(path string) (map[string]interface{}, error) {
	req, _ := http.NewRequest("GET", baseURL+path, nil)
	req.Header.Set("Accept", "application/vnd.api+json")
	req.Header.Set("Content-Type", "application/vnd.api+json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar ao Kitsu: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta: %w", err)
	}

	return result, nil
}

func (c *Client) SearchAnime(name string) ([]models.Anime, error) {
	path := fmt.Sprintf("/anime?filter[text]=%s&page[limit]=10", url.QueryEscape(name))

	result, err := c.get(path)
	if err != nil {
		return nil, err
	}

	dataList, ok := result["data"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("resposta inválida do Kitsu")
	}

	var animes []models.Anime
	for _, item := range dataList {
		data := item.(map[string]interface{})
		animes = append(animes, parseAnime(data))
	}

	return animes, nil
}

func (c *Client) GetEpisodes(kitsuID string, page int) ([]models.Episode, error) {
	offset := (page - 1) * 20
	path := fmt.Sprintf("/anime/%s/episodes?page[limit]=20&page[offset]=%d", kitsuID, offset)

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
		attrs, ok := ep["attributes"].(map[string]interface{})
		if !ok {
			continue
		}

		episode := models.Episode{}

		if num, ok := attrs["number"].(float64); ok {
			episode.Number = int(num)
		}
		if title, ok := attrs["canonicalTitle"].(string); ok {
			episode.Title = title
		}
		if dur, ok := attrs["length"].(float64); ok {
			episode.Duration = int(dur)
		}
		if aired, ok := attrs["airdate"].(string); ok {
			episode.AirDate = aired
		}

		episodes = append(episodes, episode)
	}

	return episodes, nil
}

func parseAnime(data map[string]interface{}) models.Anime {
	anime := models.Anime{Source: models.SourceKitsu}

	if id, ok := data["id"].(string); ok {
		anime.ID = "kitsu:" + id
	}

	attrs, ok := data["attributes"].(map[string]interface{})
	if !ok {
		return anime
	}

	if titles, ok := attrs["titles"].(map[string]interface{}); ok {
		if en, ok := titles["en"].(string); ok && en != "" {
			anime.Title = en
		} else if enJp, ok := titles["en_jp"].(string); ok {
			anime.Title = enJp
		}
	}

	if synopsis, ok := attrs["synopsis"].(string); ok {
		if len(synopsis) > 280 {
			synopsis = synopsis[:280] + "..."
		}
		anime.Description = synopsis
	}

	if eps, ok := attrs["episodeCount"].(float64); ok {
		anime.Episodes = int(eps)
	}

	if status, ok := attrs["status"].(string); ok {
		switch status {
		case "finished":
			anime.Status = "Finalizado"
		case "current":
			anime.Status = "Em exibição"
		case "upcoming":
			anime.Status = "Em breve"
		default:
			anime.Status = status
		}
	}

	if rating, ok := attrs["averageRating"].(string); ok {
		var score float64
		fmt.Sscanf(rating, "%f", &score)
		anime.Score = score / 10
	}

	if cover, ok := attrs["posterImage"].(map[string]interface{}); ok {
		if large, ok := cover["large"].(string); ok {
			anime.CoverURL = large
		}
	}

	return anime
}