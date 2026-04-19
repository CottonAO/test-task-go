package task

import (
	"encoding/json"
	"errors"
	"time"
)

type RecurrenceType string

const (
	RecurrenceNone     RecurrenceType = ""
	RecurrenceDaily    RecurrenceType = "daily"
	RecurrenceMonthly  RecurrenceType = "monthly"
	RecurrenceSpecific RecurrenceType = "specific_dates"
	RecurrenceOddEven  RecurrenceType = "odd_even"
)

func CalculateOccurrences(recurType RecurrenceType, patternJSON string, startDate time.Time, limit int) ([]time.Time, error) {
	switch recurType {
	case RecurrenceDaily:
		var p struct {
			Interval int `json:"interval"`
		}
		if err := json.Unmarshal([]byte(patternJSON), &p); err != nil {
			return nil, err
		}
		if p.Interval <= 0 {
			return nil, errors.New("daily interval must be > 0")
		}
		dates := make([]time.Time, 0, limit)
		current := startDate
		for i := 0; i < limit; i++ {
			dates = append(dates, current)
			current = current.AddDate(0, 0, p.Interval)
		}
		return dates, nil

	case RecurrenceMonthly:
		var p struct {
			DayOfMonth int `json:"day_of_month"`
		}
		if err := json.Unmarshal([]byte(patternJSON), &p); err != nil {
			return nil, err
		}
		if p.DayOfMonth < 1 || p.DayOfMonth > 30 {
			return nil, errors.New("day_of_month must be between 1 and 30")
		}
		dates := make([]time.Time, 0, limit)
		year, month, _ := startDate.Date()
		candidate := time.Date(year, month, p.DayOfMonth, 0, 0, 0, 0, time.UTC)
		if candidate.Before(startDate) {
			candidate = candidate.AddDate(0, 1, 0)
		}
		current := candidate
		for i := 0; i < limit; i++ {
			dates = append(dates, current)
			current = current.AddDate(0, 1, 0)
		}
		return dates, nil

	case RecurrenceSpecific:
		var p struct {
			Dates []string `json:"dates"`
		}
		if err := json.Unmarshal([]byte(patternJSON), &p); err != nil {
			return nil, err
		}
		if len(p.Dates) == 0 {
			return nil, errors.New("specific dates list is empty")
		}
		dates := make([]time.Time, 0)
		for _, dateStr := range p.Dates {
			t, err := time.Parse("2006-01-02", dateStr)
			if err != nil {
				continue // или вернуть ошибку, если строгая валидация нужна
			}
			if t.Before(startDate) {
				continue
			}
			dates = append(dates, t)
			// limit не используется — берём все будущие даты
		}
		return dates, nil

	case RecurrenceOddEven:
		var p struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal([]byte(patternJSON), &p); err != nil {
			return nil, err
		}
		if p.Type != "odd" && p.Type != "even" {
			return nil, errors.New("type must be 'odd' or 'even'")
		}
		isOdd := p.Type == "odd"
		dates := make([]time.Time, 0, limit)
		current := startDate
		for len(dates) < limit {
			day := current.Day()
			if (isOdd && day%2 != 0) || (!isOdd && day%2 == 0) {
				dates = append(dates, current)
			}
			current = current.AddDate(0, 0, 1)
		}
		return dates, nil

	default:
		return nil, errors.New("unknown recurrence type")
	}
}
