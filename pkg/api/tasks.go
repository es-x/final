package api

import (
	"net/http"

	"github.com/es-x/final/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50) // в параметре максимальное количество записей

	if tasks == nil {
		tasks = []*db.Task{}
	}

	if err != nil {
		writeJson(w, nil, err)
		return
	}
	writeJson(w, TasksResp{
		Tasks: tasks,
	}, nil)
}
