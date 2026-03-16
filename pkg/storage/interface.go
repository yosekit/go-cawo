package storage

import "github.com/yosekit/go-cawo/pkg/scheduler"

type Storage interface {
	CreateJob(job *scheduler.Job) error
	GetJob(id string) (*scheduler.Job, error)
	ListJobs(limit, offset int) ([]*scheduler.Job, error)
	UpdateJob(job *scheduler.Job) error
	DeleteJob(id string) error
	Close() error
}
