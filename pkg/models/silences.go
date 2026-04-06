package models

import (
	"errors"
)

var (
	ErrSilencesNotFound = errors.New("Silences Not Configured")
)

type Silences struct {
	Id           int64  `json:"id" binding:"Required"`
	OrgId        int64  `json:"org_id"`
	Active       bool   `json:"active"`
	Timezone     string `json:"timezone"`
	StartEntryId int    `json:"start_entry_id"`
	EndEntryId   int    `json:"end_entry_id"`
	StartSecond  string `json:"start_second"`
	StartMinute  string `json:"start_minute"`
	StartHour    string `json:"start_hour"`
	EndSecond    string `json:"end_second"`
	EndMinute    string `json:"end_minute"`
	EndHour      string `json:"end_hour"`
	DayMonth     string `json:"day_month"`
	Month        string `json:"month"`
	DayWeek      string `json:"day_week"`
}

type GetSilencesQuery struct {
	Result *Silences
}

type GetSilencesByIdQuery struct {
	Id     int64
	Result *Silences
}

type AddSilencesCommand struct {
	Silences
	Result *Silences
}

type UpdateSilencesCommand struct {
	Silences
	Result *Silences
}
