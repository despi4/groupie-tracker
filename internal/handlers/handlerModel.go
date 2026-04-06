package handlers

import (
	"groupie-tracker/internal/handlers/errorHandle"
	"groupie-tracker/internal/service"
	"html/template"
)

type Handler struct {
	tmpl    *template.Template
	service *service.GroupService
	err     *errorHandle.ErrorHandle
}