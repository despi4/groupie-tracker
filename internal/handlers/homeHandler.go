package handlers

import (
	"groupie-tracker/internal/handlers/errorHandle"
	"groupie-tracker/internal/models"
	"groupie-tracker/internal/service"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func NewHandler(tmpl *template.Template, service *service.GroupService) *Handler {
	return &Handler{
		tmpl:    tmpl,
		service: service,
		err:     errorHandle.NewErrorHandle(tmpl),
	}
}

func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	f := filter(r)
	
	var (
		flag    bool
		artists []models.Group
		err     error
	)

	if f != nil {
		artists, err = h.service.GetByFilter(f)
		flag = true
		if err != nil {
			h.err.ErrorRender(w, &errorHandle.HTTPError{Code: http.StatusBadRequest, Message: "Bad Request Error"})
			log.Println("Bad Request - 400")
			return
		}
	}

	if len(artists) == 0 && !flag {
		artists, err = h.service.GetFullGroups()
	}

	if err != nil {
		h.err.ErrorRender(w, &errorHandle.HTTPError{Code: http.StatusInternalServerError, Message: "Internal Server Error"})
		log.Println("Internal Server Error - 500")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err = PageRender(w, h.tmpl, artists)
	if err != nil {
		h.err.ErrorRender(w, &errorHandle.HTTPError{Code: http.StatusInternalServerError, Message: "Internal Server Error"})
		log.Println("Internal Server Error - 500")
		return
	}

	log.Println("HomeHandler succesful execute...")
}

func filter(r *http.Request) *models.Filter {
	var (
		queryParams = r.URL.Query()
		name        = queryParams.Get("name")
		minYear     = queryParams.Get("minYear")
		maxYear     = queryParams.Get("maxYear")
		members     = queryParams.Get("members")
	)

	if members == "" && name == "" && minYear == "" && maxYear == "" {
		return nil
	}

	log.Printf("Name: %v\nDuration: %v - %v\nMembers: %v\n", name, minYear, maxYear, members)

	min, err := strconv.Atoi(minYear)
	if err != nil {
		min = 0
	}

	max, err := strconv.Atoi(maxYear)
	if err != nil {
		max = 0
	}

	data := &models.Filter{
		Name:          name,
		MinYear:       min,
		MaxYear:       max,
		MemberNumbers: members,
	}

	return data
}
