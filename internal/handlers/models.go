package handlers

import (
	"time"

	"studigame/internal/game"
)

// Character holds a player character for a specific edition.
type Character struct {
	ID             int64
	UserID         int64
	EditionID      int64
	EditionSlug    string
	EditionName    string
	Name           string
	SubjectID      int64
	SubjectName    string
	MoneyCents     int
	ContainerLevel int
	Mood           int
	// ECTSCents is exam credit in hundredths of an ECTS point.
	ECTSCents int
	// Degrees counts finished degrees, each a permanent bonus.
	Degrees int
	// DonatedCents is everything that ever overflowed the container.
	DonatedCents int
	// WGID is the flat share the character lives in; 0 means none.
	WGID int64
	City string
	// BafogNextAt is the next BAföG payout; nil means the student has not applied.
	BafogNextAt *time.Time
	// CaffeineUntil is when a coffee boost runs out; nil means no boost.
	CaffeineUntil *time.Time
}

// Edition is a separate game world (MVP: one fictional uni-city).
type Edition struct {
	ID     int64
	Slug   string
	Name   string
	Active bool
}

// Subject is a Studienfach, the class system of the game.
type Subject struct {
	ID        int64
	EditionID int64
	Name      string
}

// Semester is the current semester, 1 to 6.
func (c Character) Semester() int { return game.Semester(c.ECTSCents) }

// Title is the academic title, "" before the first degree.
func (c Character) Title() string { return game.DegreeTitle(c.Degrees) }
