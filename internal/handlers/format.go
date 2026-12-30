package handlers

import (
	"strconv"
	"time"
)

// gameLocation is the wall clock players read: the imaginary uni-city has
// German time, no matter where the server runs.
var gameLocation = mustLoadLocation("Europe/Berlin")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}

// formatClock renders a time as the local wall clock, e.g. "14:35 Uhr".
func formatClock(t time.Time) string {
	return t.In(gameLocation).Format("15:04") + " Uhr"
}

// formatStamp renders date and time for lists, e.g. "30.12. 14:35".
func formatStamp(t time.Time) string {
	return t.In(gameLocation).Format("02.01. 15:04")
}

// formatDuration renders a duration in German short form, e.g. "4 h 5 min".
// It truncates rather than rounds, so a countdown never shows more time than is left.
func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "fertig"
	}
	if d < time.Minute {
		return strconv.Itoa(int(d.Seconds())) + " s"
	}
	d = d.Truncate(time.Minute)
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	switch {
	case hours > 0 && minutes > 0:
		return strconv.Itoa(hours) + " h " + strconv.Itoa(minutes) + " min"
	case hours > 0:
		return strconv.Itoa(hours) + " h"
	default:
		return strconv.Itoa(minutes) + " min"
	}
}
