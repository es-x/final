package api

import (
	"errors"
	"net/http"

	"github.com/es-x/final/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	idVals, okId := q["id"]

	if !okId || len(idVals) == 0 || idVals[0] == "" {
		writeJson(w, http.StatusBadRequest, nil, errors.New("не указан идентификатор"))
		return
	}

	g, err := db.GetTask(idVals[0])
	if err != nil {
		writeJson(w, http.StatusNotFound, nil, errors.New("задача не найдена"))
		return
	}
	err = db.DeleteTask(g.ID)
	if err != nil {
		writeJson(w, http.StatusNotFound, nil, errors.New("задача не найдена"))
		return
	}
	writeJson(w, http.StatusOK, Id{}, nil)
}
