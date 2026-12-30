package main

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"studigame/internal/db"
	"studigame/internal/handlers"
)

const usage = `usage: server                  start the web server
       server backup FILE      write a consistent copy of the live database
       server reports          list reported players and messages
       server ban NAME         lock a player out, hide the character, end the tenancy
       server unban NAME       undo a ban`

// admin runs one maintenance command against the database and exits. There is
// no admin web interface on purpose: shell access is the permission check.
func admin(conn *sql.DB, args []string) error {
	switch {
	case args[0] == "backup" && len(args) == 2:
		return db.Backup(conn, args[1])
	case args[0] == "reports" && len(args) == 1:
		return printReports(conn)
	case args[0] == "ban" && len(args) == 2:
		return setBanned(conn, args[1], true)
	case args[0] == "unban" && len(args) == 2:
		return setBanned(conn, args[1], false)
	default:
		return errors.New(usage)
	}
}

func setBanned(conn *sql.DB, name string, banned bool) error {
	if err := handlers.SetBanned(conn, name, banned); err != nil {
		return fmt.Errorf("player %q: %w", name, err)
	}
	fmt.Println("ok")
	return nil
}

func printReports(conn *sql.DB) (retErr error) {
	rows, err := conn.Query(
		`SELECT r.created_at, COALESCE(c.name, '(gelöscht)'), t.name, r.body
		 FROM reports r LEFT JOIN characters c ON c.id = r.reporter_id JOIN characters t ON t.id = r.target_id
		 ORDER BY r.id DESC LIMIT 100`)
	if err != nil {
		return err
	}
	defer func() { retErr = errors.Join(retErr, rows.Close()) }()
	for rows.Next() {
		var at time.Time
		var reporter, target, body string
		if err := rows.Scan(&at, &reporter, &target, &body); err != nil {
			return err
		}
		fmt.Printf("%s  %s meldet %s: %q\n", at.Format("2006-01-02 15:04"), reporter, target, body)
	}
	return rows.Err()
}
