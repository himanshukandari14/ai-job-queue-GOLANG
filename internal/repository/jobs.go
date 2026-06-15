package repository

import (
	"ai-job-queue/internal/models"
	"ai-job-queue/internal/store"
)

type JobRepository struct{}

func NewJobRepository() *JobRepository {
	return &JobRepository{}
}

func (r *JobRepository) GetAll() []models.Job {
	return store.Jobs
}

