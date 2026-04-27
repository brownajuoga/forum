package handlers

import (
	"database/sql"
	"net/http"

	"learn.zone01kisumu.ke/git/aabrown/forum/internal/auth"
)

func BuildViewData(db *sql.DB, r *http.Request, data map[string]interface{}) map[string]interface{} {
	if data == nil {
		data = map[string]interface{}{}
	}

	data["IsAuthenticated"] = false

	if db == nil || r == nil {
		return data
	}

	token, err := auth.GetCookieValue(r)
	if err != nil {
		return data
	}

	userID, err := auth.Validate(db, token)
	if err != nil {
		return data
	}

	data["IsAuthenticated"] = true
	data["CurrentUserID"] = userID
	return data
}
