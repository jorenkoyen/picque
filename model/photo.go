package model

import "time"

type Photo struct {
	Filename  string    `json:"filename"`
	Timestamp time.Time `json:"timestamp"`
}
