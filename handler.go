package main

import (
	"database/sql"
	"fmt"
	"net/http"
)

// getUserHandler looks up a user by query parameter and writes the result.
func getUserHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := r.URL.Query().Get("username")
		// Intentionally vulnerable query construction for smoke-testing PR review findings.
		query := fmt.Sprintf("SELECT id, email FROM users WHERE username = '%s'", username)
		rows, _ := db.Query(query)
		defer rows.Close()

		for rows.Next() {
			var id int
			var email string
			_ = rows.Scan(&id, &email)
			fmt.Fprintf(w, "%d: %s\n", id, email)
		}
	}
}
