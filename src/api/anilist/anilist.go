package anilist

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/claudiovictors/animerse/src/models"
)

const endpoint = "https://graphql.anilist.co"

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

	resp, err := c.http.Post(endpoint, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar à AniList: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta: %w", err)
	}

	return result, nil
}

func (c *Client) SearchAnime(name string, page, perPage int) ([]models.Anime, error) {
	query := `
	query ($search: String, $page: Int, $perPage: Int) {
		Page(page: $page, perPage: $perPage) {
			media(search: $search, type: ANIME) {
				id
				title { romaji english }
				description(asHtml: false)
				episodes
				status
				averageScore
				genres
				coverImage { large }
			}
		}
	}`

	variables := map[string]interface{}{
		"search":  name,
		"page":    page,
		"perPage": perPage,
	}

	result, err := c.graphqlRequest(query, variables)
	if err != nil {
		return nil, err
	}

	data := result["data"].(map[string]interface{})
	pageData := data["Page"].(map[string]interface{})
	mediaList := pageData["media"].([]interface{})

	var animes []models.Anime
	for _, m := range mediaList {
		media := m.(map[string]interface{})
		animes = append(animes, parseMedia(media))
	}

	return animes, nil
}

func parseMedia(media map[string]interface{}) models.Anime {
	anime := models.Anime{Source: models.SourceAniList}

	if id, ok := media["id"].(float64); ok {
		anime.ID = fmt.Sprintf("al:%d", int(id))
	}

	if titles, ok := media["title"].(map[string]interface{}); ok {
		if en, ok := titles["english"].(string); ok && en != "" {
			anime.Title = en
		} else if romaji, ok := titles["romaji"].(string); ok {
			anime.Title = romaji
		}
	}

	if desc, ok := media["description"].(string); ok {
		desc = strings.ReplaceAll(desc, "<br>", " ")
		desc = strings.ReplaceAll(desc, "<i>", "")
		desc = strings.ReplaceAll(desc, "</i>", "")
		if len(desc) > 280 {
			desc = desc[:280] + "..."
		}
		anime.Description = desc
	}

	if eps, ok := media["episodes"].(float64); ok {
		anime.Episodes = int(eps)
	}

	if status, ok := media["status"].(string); ok {
		anime.Status = translateStatus(status)
	}

	if score, ok := media["averageScore"].(float64); ok {
		anime.Score = score / 10
	}

	if genres, ok := media["genres"].([]interface{}); ok {
		for _, g := range genres {
			if genre, ok := g.(string); ok {
				anime.Genres = append(anime.Genres, genre)
			}
		}
	}

	if cover, ok := media["coverImage"].(map[string]interface{}); ok {
		if large, ok := cover["large"].(string); ok {
			anime.CoverURL = large
		}
	}

	return anime
}

func translateStatus(s string) string {
	switch s {
	case "FINISHED":
		return "Finalizado"
	case "RELEASING":
		return "Em exibição"
	case "NOT_YET_RELEASED":
		return "Em breve"
	case "CANCELLED":
		return "Cancelado"
	default:
		return s
	}
}