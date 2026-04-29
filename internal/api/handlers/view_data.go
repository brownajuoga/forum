package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/auth"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
)

func BuildViewData(db *sql.DB, r *http.Request, data map[string]interface{}) map[string]interface{} {
	if data == nil {
		data = map[string]interface{}{}
	}

	data["IsAuthenticated"] = false

	if db == nil || r == nil {
		return data
	}

	categoryRepo := repositories.NewCategoryRepository(db)
	if categories, err := categoryRepo.ListAllCategories(); err == nil {
		data["Categories"] = categories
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

	// Resolve username for display, if possible
	if uid, err := uuid.FromString(userID); err == nil {
		userRepo := repositories.NewUserRepo(db)
		if user, err := userRepo.GetUserByID(uid); err == nil && user != nil {
			data["CurrentUserName"] = user.UserName
		}
	}

	return data
}
