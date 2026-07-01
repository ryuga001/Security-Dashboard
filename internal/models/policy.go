package models

type Policy struct {
	ID        int    `json:"id"`
	Path      string `json:"path"`
	Extension string `json:"extension"`
	Action    string `json:"action"`
}
