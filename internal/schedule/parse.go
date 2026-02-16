package schedule

import (
	"fmt"
	"strconv"
	"strings"
)

type Type int

const (
	TypeInterval Type = iota
	TypeCalendar
)

type CalendarEntry struct {
	Hour    *int `json:"hour,omitempty"`
	Minute  *int `json:"minute,omitempty"`
	Weekday *int `json:"weekday,omitempty"` // 0=Sunday, 1=Monday, ..., 6=Saturday
}

type Schedule struct {
	Type      Type
	Interval  int             // seconds, for TypeInterval
	Calendars []CalendarEntry // for TypeCalendar
	Raw       string          // original input
}

var dayMap = map[string]int{
	"sun": 0, "sunday": 0,
	"mon": 1, "monday": 1,
	"tue": 2, "tuesday": 2,
	"wed": 3, "wednesday": 3,
	"thu": 4, "thursday": 4,
	"fri": 5, "friday": 5,
	"sat": 6, "saturday": 6,
}

func Parse(input string) (*Schedule, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, fmt.Errorf("empty schedule")
	}

	// Try interval format: "5m", "1h", "30s", "2d"
	if sched, err := parseInterval(input); err == nil {
		return sched, nil
	}

	// Try time-only format: "7:00", "14:30"
	if sched, err := parseTimeOnly(input); err == nil {
		return sched, nil
	}

	// Try day-range + time: "mon-fri 9:00", "sat 10:30"
	if sched, err := parseDayTime(input); err == nil {
		return sched, nil
	}

	return nil, fmt.Errorf("unrecognized schedule format: %q. Examples: 5m, 1h, 7:00, mon-fri 9:00", input)
}

func parseInterval(input string) (*Schedule, error) {
	if len(input) < 2 {
		return nil, fmt.Errorf("too short")
	}

	unit := input[len(input)-1]
	numStr := input[:len(input)-1]

	num, err := strconv.Atoi(numStr)
	if err != nil {
		return nil, fmt.Errorf("not an interval")
	}

	if num <= 0 {
		return nil, fmt.Errorf("interval must be positive")
	}

	var seconds int
	switch unit {
	case 's':
		seconds = num
	case 'm':
		seconds = num * 60
	case 'h':
		seconds = num * 3600
	case 'd':
		seconds = num * 86400
	default:
		return nil, fmt.Errorf("unknown unit: %c", unit)
	}

	return &Schedule{
		Type:     TypeInterval,
		Interval: seconds,
		Raw:      input,
	}, nil
}

func parseTimeOnly(input string) (*Schedule, error) {
	hour, minute, err := parseTime(input)
	if err != nil {
		return nil, err
	}

	return &Schedule{
		Type: TypeCalendar,
		Calendars: []CalendarEntry{
			{Hour: &hour, Minute: &minute},
		},
		Raw: input,
	}, nil
}

func parseDayTime(input string) (*Schedule, error) {
	parts := strings.Fields(input)
	if len(parts) != 2 {
		return nil, fmt.Errorf("expected 'day(s) time' format")
	}

	dayPart := strings.ToLower(parts[0])
	timePart := parts[1]

	hour, minute, err := parseTime(timePart)
	if err != nil {
		return nil, fmt.Errorf("invalid time: %w", err)
	}

	days, err := parseDays(dayPart)
	if err != nil {
		return nil, fmt.Errorf("invalid days: %w", err)
	}

	var entries []CalendarEntry
	for _, day := range days {
		d := day
		entries = append(entries, CalendarEntry{
			Hour:    &hour,
			Minute:  &minute,
			Weekday: &d,
		})
	}

	return &Schedule{
		Type:      TypeCalendar,
		Calendars: entries,
		Raw:       input,
	}, nil
}

func parseTime(input string) (int, int, error) {
	parts := strings.Split(input, ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("expected HH:MM format")
	}

	hour, err := strconv.Atoi(parts[0])
	if err != nil || hour < 0 || hour > 23 {
		return 0, 0, fmt.Errorf("invalid hour: %s", parts[0])
	}

	minute, err := strconv.Atoi(parts[1])
	if err != nil || minute < 0 || minute > 59 {
		return 0, 0, fmt.Errorf("invalid minute: %s", parts[1])
	}

	return hour, minute, nil
}

func parseDays(input string) ([]int, error) {
	// Single day: "mon"
	if day, ok := dayMap[input]; ok {
		return []int{day}, nil
	}

	// Day range: "mon-fri"
	if strings.Contains(input, "-") {
		parts := strings.SplitN(input, "-", 2)
		start, ok1 := dayMap[parts[0]]
		end, ok2 := dayMap[parts[1]]
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("unknown day in range: %s", input)
		}

		var days []int
		if start <= end {
			for d := start; d <= end; d++ {
				days = append(days, d)
			}
		} else {
			// Wrap around: e.g. fri-mon = 5,6,0,1
			for d := start; d <= 6; d++ {
				days = append(days, d)
			}
			for d := 0; d <= end; d++ {
				days = append(days, d)
			}
		}
		return days, nil
	}

	// Comma-separated: "mon,wed,fri"
	if strings.Contains(input, ",") {
		parts := strings.Split(input, ",")
		var days []int
		for _, p := range parts {
			day, ok := dayMap[strings.TrimSpace(p)]
			if !ok {
				return nil, fmt.Errorf("unknown day: %s", p)
			}
			days = append(days, day)
		}
		return days, nil
	}

	return nil, fmt.Errorf("unknown day format: %s", input)
}
