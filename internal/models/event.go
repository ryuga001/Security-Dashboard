package models

type Event struct {
	ID        int    `json:"id"`
	Hostname  string `json:"hostname"`
	Filepath  string `json:"filepath"`
	EventType string `json:"event_type"`
}
