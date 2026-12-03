package models

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type HolidayCalendar struct {
	ID    int64                      `json:"-"`
	Year  int                        `json:"year"`
	Dates db.JSON[map[string]string] `json:"dates"`
}

type HolidayYears map[int]map[string]string

func LoadHolidayYears(ctx context.Context, first, last int) (HolidayYears, error) {
	rows, err := model.Query[HolidayCalendar]().WhereBetween("year", first, last).Get(ctx)
	if err != nil {
		return nil, err
	}

	years := make(HolidayYears, len(rows))
	for _, row := range rows {
		years[row.Year] = row.Dates.V
	}
	return years, nil
}

func (years HolidayYears) Name(day date.Date) string {
	return years[day.Year][day.String()]
}
