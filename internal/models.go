package internal

import "time"

type Category string

const (
	WorkCategory     Category = "WORK"
	PersonalCategory Category = "PERSONAL"
)

type Status uint16

const (
	InboxStatus Status = iota
	Today
	Done
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Category  Category  `json:"category"`
	Status    Status    `json:"status"`
	EstimateM int       `json:"estimate_minutes"`     // avoid overbooking
	BlockTime string    `json:"block_time,omitempty"` // e.g. "14:00"
	CreatedAt time.Time `json:"created_at"`
}
