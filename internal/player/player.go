package player

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Result string `json:"result"`
	Player Player `json:"payload"`
}

type Player struct {
	Id       string          `json:"id"`
	Avatar   string          `json:"avatar"`
	Country  string          `json:"country"`
	Nickname string          `json:"nickname"`
	Games    map[string]Game `json:"games"`
}

type Game struct {
	FaceitElo  int    `json:"faceit_elo"`
	SkillLevel int    `json:"skill_level"`
	Region     string `json:"region"`
}

func GetPlayer(nickname string) (*Player, error) {

	client := &http.Client{}

	url := "https://www.faceit.com/api/users/v1/nicknames/" + nickname

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var response Response

	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return nil, err
	}

	return &response.Player, nil
}
