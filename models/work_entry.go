package models

import (
	"time"

	"go.laravel.com/date"
)

const WorkdayMinutes = 7*60 + 30

type WorkEntry struct {
	ID           int64     `json:"-"`
	UserID       int64     `json:"-"`
	WorkedOn     date.Date `json:"-"`
	StartMinute  int       `json:"startMinute"`
	EndMinute    int       `json:"endMinute"`
	BreakMinutes int       `json:"breakMinutes"`
	SickMinutes  int       `json:"sickMinutes"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}

func (e WorkEntry) ShiftMinutes() int {
	return (e.EndMinute - e.StartMinute + 24*60) % (24 * 60)
}

func (e WorkEntry) WorkedMinutes() int {
	return e.ShiftMinutes() - e.BreakMinutes
}

func (e WorkEntry) BalanceMinutes(holiday bool) int {
	return e.WorkedMinutes() - max(0, WorkTarget(e.WorkedOn, holiday)-e.SickMinutes)
}

func WorkTarget(day date.Date, holiday bool) int {
	if holiday || day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
		return 0
	}
	return WorkdayMinutes
}
