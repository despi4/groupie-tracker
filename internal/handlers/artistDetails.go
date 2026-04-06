package handlers

import (
	"groupie-tracker/internal/handlers/errorHandle"
	"groupie-tracker/internal/models"
	"log"
	"net/http"
	"strconv"
)

func (h *Handler) ArtistHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		h.err.ErrorRender(w, &errorHandle.HTTPError{Code: http.StatusNotFound, Message: "Not Found"})
		log.Println("Not Found - 404", err)
		return
	}

	artist, err := h.service.GetByIdGroup(id)
	if err != nil {
		h.err.ErrorRender(w, &errorHandle.HTTPError{Code: http.StatusNotFound, Message: "Not Found"})
		log.Println("Not Found - 404", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err = PageRender(w, h.tmpl, []models.Group{*artist})
	if err != nil {
		h.err.ErrorRender(w, &errorHandle.HTTPError{Code: http.StatusInternalServerError, Message: "Internal Server Error"})
		log.Println("Internal Server Error - 500")
		return
	}

	log.Println("HomeHandler succesful execute...")
}
