package handlers

import (
	"log"
	"net/http"

	"github.com/Godwin-Coding/we-listen/backend/internal/models"
)

// GET /api/topics
func (h *Handler) ListTopicsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), "SELECT id, title FROM topics ORDER BY id") //Query for many rows, QueryRow for one row
	if err != nil {
		log.Println("failed to query topics: ", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	defer rows.Close()

	// [] --> type is a slice
	// models.Topic --> type of element the slice holds
	// {} --> initialise as empty
	topics := []models.Topic{}

	for rows.Next() { //returns false when no more rows to iterate over
		var t models.Topic
		err := rows.Scan(&t.ID, &t.Title) // writes the row values into t directly, possible due to &

		if err != nil { // cannot write into t properly, possible column mismatch\
			log.Println("failed to scan topic: ", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		topics = append(topics, t)
	}

	err = rows.Err()
	if err != nil { //error with connection to db halfway, need to account for this separately as db error during for loop is as if the for loop iterated through all the rows
		log.Println("failed to iterate through topics, possible db connection error: ", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, topics)
}
