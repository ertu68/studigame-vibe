package game

import "math"

// WG rules. The shared cash box has no withdrawal on purpose: otherwise a WG
// would be a way to move money between accounts.
const (
	WGFoundCostCents = 5000 // 50 € deposit for the flat
	WGMaxMembers     = 6
	WGMaxLevel       = 5
	wgBaseCostCents  = 6000
)

// WGUpgrade is one shared piece of equipment.
type WGUpgrade struct {
	Slug        string // also the column name in wgs
	Name        string
	Description string
	PerLevel    int // percent
}

// WGUpgrades is the fixed catalogue.
var WGUpgrades = []WGUpgrade{
	{"router", "WLAN", "3 % mehr Geld aus allen Schichten je Stufe.", 3},
	{"shelf", "Bücherregal", "3 % mehr ECTS je Stufe.", 3},
	{"coffee", "Kaffeemaschine", "Schichten kosten 4 % weniger Laune je Stufe.", 4},
}

// WGUpgradeBySlug returns an upgrade, or nil.
func WGUpgradeBySlug(slug string) *WGUpgrade {
	for i := range WGUpgrades {
		if WGUpgrades[i].Slug == slug {
			return &WGUpgrades[i]
		}
	}
	return nil
}

// WGUpgradeCostCents is the price from level to level+1, 0 at the maximum.
func WGUpgradeCostCents(level int) int {
	if level < 0 || level >= WGMaxLevel {
		return 0
	}
	return int(math.Round(wgBaseCostCents*math.Pow(float64(level+1), 1.8)/100)) * 100
}
