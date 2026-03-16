package game

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Response []GameStats

type GameStats struct {
	MatchId  string `json:"matchId"`
	Kills    string `json:"i6"`
	Deaths   string `json:"i8"`
	EloDelta string `json:"elo_delta"`
}

func GetGamesStats(playerId, game string, size int) ([]GameStats, error) {
	client := &http.Client{}

	url := fmt.Sprintf("https://www.faceit.com/api/stats/v1/stats/time/users/%s/games/%s?size=%d&game_mode=5v5", playerId, game, size)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response Response
	if err = json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return response, nil
}
