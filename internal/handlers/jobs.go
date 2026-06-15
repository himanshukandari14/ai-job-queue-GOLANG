package handlers

import (
	"encoding/json"
	"net/http"

	"ai-job-queue/internal/models"
	"ai-job-queue/internal/store"

	"github.com/go-chi/chi/v5"
)


type CreateJobRequest struct {
	Prompt string `json:"prompt"`
}

func CreateJob(w http.ResponseWriter, r *http.Request){
	var req CreateJobRequest

	err:= json.NewDecoder(r.Body).Decode(&req)

	if err!= nil {
		http.Error(w,"invalid json", http.StatusBadRequest)
	}

	job := models.Job{
		ID:"1",
		Prompt:req.Prompt,
		Status:"pending",
	}

	store.Jobs = append(store.Jobs,job) 

	w.Header().Set("Content-type","application-type")

	json.NewEncoder(w).Encode(job)
}

func GetJobs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store.Jobs)
}

func GetJob(w http.ResponseWriter, r *http.Request){
	id:=chi.URLParam(r,"id")

	for _, job:= range store.Jobs{
		if job.ID == id {
			json.NewEncoder(w).Encode(job)
			return
		}
	}

	http.Error(w,"job not found", http.StatusNotFound)
}

func DeleteJob(w http.ResponseWriter, r*http.Request){
	id:= chi.URLParam(r,"id")

	for i, job := range store.Jobs {
		if job.ID == id {
			store.Jobs = append(
				store.Jobs[:i],
				store.Jobs[i+1:]...
			)

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w,"job not found", http.StatusNotFound)
}

func CompleteJob(w http.ResponseWriter, r* http.Request){
	id:= chi.URLParam(r,"id")

	for i, job := range store.Jobs {

		if job.ID == id {
			store.Jobs[i].Status="Completed"
			return

		}
	}

	http.Error(w,"job not found", http.StatusNotFound)
}