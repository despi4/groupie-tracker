package handlers

import (
	"groupie-tracker/internal/models"
	"html/template"
	"log"
	"net/http"
)

const index = "index"
const artistDetail = "artistDetail"

type PageInfo struct {
	Artists []models.Group
}

func PageRender(w http.ResponseWriter, tmpl *template.Template, artists []models.Group) error {
	if len(artists) == 1 {
		var artist models.Group = artists[0]
		err := tmpl.ExecuteTemplate(w, artistDetail, artist)
		if err != nil {
			log.Println("Render error", err)
			return err
		}

		return nil
	}

	data := PageInfo{
		Artists: artists,
	}

	err := tmpl.ExecuteTemplate(w, index, data)

	if err != nil {
		log.Println("Render error", err)
		return err
	}

	return nil
}
