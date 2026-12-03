package handlers

import (
	"errors"
	"net/http"

	"e-commerce-backend/models"
	"e-commerce-backend/storage"

	"github.com/jackc/pgx/v5/pgxpool"
)

func StudyKitHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		kit, err := storage.GetStudyKit(r.Context(), pool)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not load the study kit.")
			return
		}
		writeJSON(w, http.StatusOK, kit)
	}
}

func AddStudyKitHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := requireUser(pool, w, r)
		if !ok {
			return
		}
		var selection models.StudyKitSelection
		if !decodeJSONBody(w, r, &selection) {
			return
		}
		cartID, err := storage.GetOrCreateCartInDB(pool, user.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not open your cart.")
			return
		}
		err = storage.AddStudyKitToCart(r.Context(), pool, cartID, selection)
		switch {
		case errors.Is(err, storage.ErrStudyKitSelection), errors.Is(err, storage.ErrStudyKitBudget):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, storage.ErrStudyKitChanged):
			writeError(w, http.StatusConflict, err.Error())
		case err != nil:
			writeError(w, http.StatusInternalServerError, "Could not add the study kit to your cart.")
		default:
			respondWithCart(pool, w, cartID)
		}
	}
}
