package main

import (
	"context"
	"fmt"
	"groupie-tracker/internal/api"
	"groupie-tracker/internal/handlers"
	"groupie-tracker/internal/handlers/errorHandle"
	"groupie-tracker/internal/middleware"
	"groupie-tracker/internal/models"
	"groupie-tracker/internal/service"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

func main() {
	funcMap := template.FuncMap{
		"minus": func(a, b int) int { return a - b },
		"add":   func(a, b int) int { return a + b },
	}

	tmpl := template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))

	/* Dependecy Injection
	это паттерн проектирования,
	при котором зависимости объекта передаются извне,
	а не создаются внутри самого объекта */

	client := api.NewClient()
	service := service.NewGroupService(client)
	ticker := time.NewTicker(time.Minute * 20)

	stopUpdater := make(chan struct{})

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		updateCache(client, service, ticker, stopUpdater)
		defer wg.Done()
	}()

	handler := handlers.NewHandler(tmpl, service)
	router := http.NewServeMux()

	router.HandleFunc("GET /{$}", handler.HomeHandler)
	router.HandleFunc("GET /artist/{id}", handler.ArtistHandler)
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var (
			code      string = strconv.Itoa(http.StatusNotFound)
			msg       string = "Not Found"
			errorPage string = "errorPage"
		)

		data := errorHandle.ErrorTmpl{
			Title:     "Error" + code,
			ErrorCode: http.StatusNotFound,
			ErrorMsg:  msg,
		}

		w.WriteHeader(http.StatusNotFound)
		tmpl.ExecuteTemplate(w, errorPage, data)
	})

	srvHandler := middleware.Logging(middleware.PanicRecovery(router))

	srv := &http.Server{
		Addr:    ":1111",
		Handler: srvHandler,
	}

	go func() {
		fmt.Println("Server started on 1111...")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Println("Server error:", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
	log.Println("Shutdown signal received (Ctrl+C)")

	// 7) Останавливаем обновлятор
	close(stopUpdater) // говорим: "выходи"
	ticker.Stop()      // останавливаем тики

	// 8) Graceful shutdown сервера (даём 5 секунд завершить запросы)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Println("shutdown error:", err)
	}

	// 9) Ждём пока обновлятор точно завершится
	wg.Wait()
	log.Println("Server stopped cleanly")
}

func updateCache(client *api.Client, sv *service.GroupService, ticker *time.Ticker, stopUpdater <-chan struct{}) {
	for {
		select {
		case t := <-ticker.C:
			log.Println("Tick at", t)

			artists, err := client.GetArtists()
			if err != nil {
				log.Println("Error get artists:", err)
				continue
			}

			groups, err := service.FetchGroupDetails(artists, client)
			if err != nil {
				log.Println("Error fetch groups:", err)
				continue
			}

			// Важно: под lock заменяем кэш быстро
			sv.Mu.Lock()
			sv.CacheAll = groups

			// Лучше пересобрать map целиком, чтобы обновлялись изменённые группы
			newMap := make(map[int]models.Group, len(groups)) // <-- см. примечание ниже
			_ = newMap

			// Примечание: ниже объясню, как правильно сделать без этой строки.
			// sv.Cache = newMap

			sv.Mu.Unlock()

		case <-stopUpdater:
			log.Println("Updater stopped")
			return
		}
	}
}
