package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/es-x/final/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	searchVals, okSearch := q["search"]

	if !okSearch || len(searchVals) == 0 || searchVals[0] == "" {
		tasks, err := db.Tasks(50) // в параметре максимальное количество записей

		if tasks == nil {
			tasks = []*db.Task{}
		}

		if err != nil {
			writeJson(w, http.StatusInternalServerError, nil, err)
			return
		}
		writeJson(w, http.StatusOK, TasksResp{
			Tasks: tasks,
		}, nil)
		return
	}

	_, err := time.Parse("02.01.2006", searchVals[0])
	if err != nil {
		g, err := db.SearchTask(searchVals[0], 50)
		if err != nil {
			writeJson(w, http.StatusNotFound, nil, errors.New("задача не найдена"))
			return
		}

		writeJson(w, http.StatusOK, TasksResp{
			Tasks: g,
		}, nil)
		return
	}
	t, err := time.Parse("02.01.2006", searchVals[0])

	gg, err := db.SearchDateTask(t.Format("20060102"), 50)
	if err != nil {
		//fmt.Println("я тут")
		writeJson(w, http.StatusNotFound, nil, errors.New("искомая дата не найдена"))
		return
	}

	writeJson(w, http.StatusOK, TasksResp{
		Tasks: gg,
	}, nil)
}
