package models

import "time"

type YetToConquerStatus string

const (
	YetToConquerPlanned   YetToConquerStatus = "planned"
	YetToConquerConquered YetToConquerStatus = "conquered"
)

type YetToConquerPlace struct {
	ID         string             `json:"id"`
	Name       string             `json:"name"`
	Address    string             `json:"address"`
	Latitude   float64            `json:"latitude"`
	Longitude  float64            `json:"longitude"`
	RouteNotes *string            `json:"route_notes,omitempty"`
	Status     YetToConquerStatus `json:"status"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

type SaveYetToConquerRequest struct {
	Name       string  `json:"name"`
	Address    string  `json:"address"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	RouteNotes *string `json:"route_notes,omitempty"`
	Status     string  `json:"status,omitempty"`
}
