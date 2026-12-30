package handlers

import (
	"errors"
	"testing"
	"time"

	"studigame/internal/game"
)

// simulate plays with a simple, sensible strategy until the first degree and
// returns the days it took: spend what is there on the next useful thing, learn
// when rich enough, work when not. It uses the real stores, so every rule and
// price counts. hours are the times of day the player looks in.
func simulate(t *testing.T, degrees int, hours []int, maxDays int) (days int) {
	t.Helper()
	conn := testDB(t)
	start := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	now := start
	d := &Deps{DB: conn, Now: func() time.Time { return now }, Roll: func() float64 { return 0.5 }}
	char := newCharacter(t, conn, "Simon", "simon@example.com")
	exec(t, conn, `UPDATE characters SET degrees = ? WHERE id = ?`, degrees, char.ID)

	for day := range maxDays {
		for i, hour := range hours {
			now = start.AddDate(0, 0, day).Add(time.Duration(hour) * time.Hour)
			var err error
			if char, err = d.settle(char); err != nil {
				t.Fatal(err)
			}
			if char.ECTSCents >= game.DegreeECTSCents && char.MoneyCents >= game.ThesisCostCents {
				return day + 1
			}
			if day == 0 && i == 0 {
				if _, err := SetBafog(conn, char, true, now); err != nil {
					t.Fatal(err)
				}
			}
			// Shopping: container up to what the thesis needs, then study gear and
			// skills. Before the last semester the player starts saving.
			if char.ContainerLevel < 3 {
				_, err := UpgradeContainer(conn, char)
				affordable(t, err)
			}
			if char.ContainerLevel >= 2 && char.ECTSCents < 15000 {
				for _, item := range []int{9, 11, 10, 4, 5} {
					_, err := PurchaseItem(conn, char, item)
					affordable(t, err)
				}
				for _, slug := range []string{"konzentration", "auftreten"} {
					_, err := StartSkillTraining(conn, char, slug, now)
					affordable(t, err)
				}
			}
			char = reload(t, conn, char)

			next := hours[(i+1)%len(hours)] - hour
			if next <= 0 {
				next += 24
			}
			length := game.CollectDurations[0]
			for _, l := range game.CollectDurations {
				if l <= time.Duration(next)*time.Hour {
					length = l
				}
			}
			// Every other look at the page goes into studying.
			kind := "klausur"
			if (day*len(hours)+i)%2 == 0 && char.MoneyCents < 30000 || char.ECTSCents >= game.DegreeECTSCents {
				kind = "job"
			}
			if err := StartAction(conn, char, kind, length, now); err != nil {
				t.Fatal(err)
			}
		}
	}
	return maxDays + 1
}

// affordable lets the refusals pass that a player would simply shrug off.
func affordable(t *testing.T, err error) {
	t.Helper()
	for _, ok := range []error{nil, ErrNotEnoughMoney, ErrContainerMax, ErrSkillTrainingRunning, ErrSkillAtMax, ErrCannotPurchase} {
		if errors.Is(err, ok) {
			return
		}
	}
	t.Fatal(err)
}

// The plan: this tireless player, never idle and never spending on anything
// useless, needs about three weeks for a first degree. People take longer. Change a rate or a
// price and this tells what it does to the game.
func TestPacing(t *testing.T) {
	tests := []struct {
		name     string
		degrees  int
		hours    []int
		min, max int
	}{
		{"casual, twice a day", 0, []int{8, 20}, 18, 42},
		{"regular, four times a day", 0, []int{8, 13, 18, 23}, 14, 28},
		{"keen, eight times a day", 0, []int{7, 9, 12, 14, 17, 19, 21, 23}, 14, 28},
		{"regular, second degree", 1, []int{8, 13, 18, 23}, 12, 26},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			days := simulate(t, tt.degrees, tt.hours, 90)
			t.Logf("degree after %d days", days)
			if days < tt.min || days > tt.max {
				t.Errorf("degree after %d days, want %d to %d", days, tt.min, tt.max)
			}
		})
	}
}
