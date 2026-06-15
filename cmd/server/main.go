package main

import (
	"ai-job-queue/internal/handlers"
	"net/http"

	"github.com/go-chi/chi/v5"
)
import mymiddleware "ai-job-queue/internal/middleware"

func main(){
	r := chi.NewRouter()
	r.Use(mymiddleware.Logger)

	r.Route("/jobs", func( r chi.Router){

		r.Get("/", handlers.GetJobs)
		r.Post("/", handlers.CreateJob)
		r.Delete("/{id}", handlers.DeleteJob)
		r.Get("/{id}", handlers.GetJob)
		r.Patch("/{id}/complete",handlers.CompleteJob)

	})
	


	http.ListenAndServe(":8080", r)
}