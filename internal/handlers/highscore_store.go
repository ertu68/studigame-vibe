package handlers

import "database/sql"

// RankRow is one player in a list.
type RankRow struct {
	Rank int
	Character
	WGName string
}

// Highscore orders: the academic ranking and the most generous (or clumsiest)
// students.
const (
	orderStudy     = `c.degrees DESC, c.ects_cents DESC, c.id`
	orderDonations = `c.donated_cents DESC, c.id`
)

// Highscore returns the top players of an edition; order is one of the
// constants above.
func Highscore(db *sql.DB, editionID int64, order string, limit int) ([]RankRow, error) {
	return queryRanks(db, `WHERE c.edition_id = ? AND u.banned = FALSE ORDER BY `+order+` LIMIT ?`, editionID, limit)
}

// WGMembers lists who lives in a WG, best student first.
func WGMembers(db *sql.DB, wgID, editionID int64) ([]RankRow, error) {
	return queryRanks(db, `WHERE c.wg_id = ? AND c.edition_id = ? ORDER BY `+orderStudy, wgID, editionID)
}

func queryRanks(db *sql.DB, tail string, args ...any) (out []RankRow, retErr error) {
	// #nosec G202 G701 -- tail is one of the constants above, values are bound.
	rows, err := db.Query(`
		SELECT c.id, c.name, s.name, c.degrees, c.ects_cents, c.donated_cents, COALESCE(c.wg_id, 0), COALESCE(w.name, '')
		FROM characters c
		JOIN users u ON u.id = c.user_id
		JOIN subjects s ON s.id = c.subject_id
		LEFT JOIN wgs w ON w.id = c.wg_id `+tail, args...)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &retErr)
	for rows.Next() {
		r := RankRow{Rank: len(out) + 1}
		if err := rows.Scan(&r.ID, &r.Name, &r.SubjectName, &r.Degrees, &r.ECTSCents, &r.DonatedCents, &r.WGID, &r.WGName); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// StudyRank is a character's place in the academic ranking.
func StudyRank(db *sql.DB, char Character) (rank int, err error) {
	err = db.QueryRow(
		`SELECT COUNT(*) + 1 FROM characters c JOIN users u ON u.id = c.user_id
		 WHERE c.edition_id = ?1 AND u.banned = FALSE AND c.id <> ?4
		   AND (c.degrees > ?2 OR (c.degrees = ?2 AND (c.ects_cents > ?3 OR (c.ects_cents = ?3 AND c.id < ?4))))`,
		char.EditionID, char.Degrees, char.ECTSCents, char.ID).Scan(&rank)
	return rank, err
}
