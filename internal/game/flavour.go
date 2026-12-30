package game

// flavours are one-liners per action kind. They change nothing but the mood of
// the person reading them.
var flavours = map[string][]string{
	"collect": {
		"Der Automat hat drei Flaschen dreimal zurückgegeben.",
		"Jemand hat dich nach dem Weg zur Party gefragt. Du kamst gerade daher.",
		"Im Gebüsch hinter der Mensa lag ein ganzer Kasten.",
		"Die Dose war zerdrückt. Der Automat war nachtragend.",
		"Ein Dozent hat dir seine Mate überlassen. Wortlos.",
	},
	"job": {
		"Du hast den Drucker repariert. Jetzt bist du der Druckermensch.",
		"Drei Stunden Bücher einsortiert, eins davon gelesen.",
		"Das Meeting hätte eine Mail sein können.",
		"Du hast eine Excel-Tabelle gerettet. Niemand hat es bemerkt.",
		"Der Chef nennt dich konsequent beim falschen Namen.",
	},
	"crime": {
		"Das Thema war Ethik.",
		"Der Kunde wollte es bitte nicht zu gut.",
		"Die Fußnoten sind frei erfunden, klingen aber solide.",
		"Übergabe auf der Toilette im dritten Stock.",
		"Bezahlt wurde in Mensakarten-Guthaben und Kleingeld.",
	},
	"klausur": {
		"Aufgabe 3 kam nicht in der Vorlesung vor. Wie immer.",
		"Der Altklausurenordner war Gold wert.",
		"Du hast das Skript zu zwei Dritteln markiert.",
		"In der Bibliothek hat jemand Chips gegessen. Vier Stunden lang.",
		"Der Prof hat gelächelt. Unklar, warum.",
	},
}

// Flavour picks a line for a resolved action; roll must be in [0,1).
func Flavour(kind string, roll float64) string {
	lines := flavours[kind]
	if len(lines) == 0 {
		return ""
	}
	// Later digits of the roll, so the line does not reveal how lucky it was.
	return lines[int(roll*1000)%len(lines)]
}
