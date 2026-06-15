package models

type Job struct {
	ID	string `json:"id"`
	Prompt string `json:"prompt"`
	Status string `json:"status"`
}

