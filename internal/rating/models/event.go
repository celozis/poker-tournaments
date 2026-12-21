package models

type Result struct {
	PlayerID int `json:"player_id"`
	Place    int `json:"place"`
}

type Finished struct {
	EventID      string   `json:"event_id"`
	TournamentID int      `json:"tournament_id"`
	ClubID       int      `json:"club_id"`
	Season       int      `json:"season"`
	Results      []Result `json:"results"`
}

type Row struct {
	PlayerID int
	Points   int
}