package models

import "time"

type Item struct {
	Id          string
	ItemId      string
	Version     int64
	Name        string
	Description string
	Quantity    int32
	CreateAt    time.Time
	UpdateAt    time.Time
}
