package service

import "time"

// WhatnotShow is the compact Whatnot show shape returned by the order report.
type WhatnotShow struct {
	Id               string     `json:"id"`
	Title            string     `json:"title"`
	Status           string     `json:"status"`
	ScheduledStartAt *time.Time `json:"scheduled_start_at"`
	EndedAt          *time.Time `json:"ended_at"`
}
