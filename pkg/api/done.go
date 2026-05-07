package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/es-x/final/pkg/db"
)

func doneHandler(w http.ResponseWriter, r *http.Request) {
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
	if strings.TrimSpace(g.Repeat) == "" {
		err = db.DeleteTask(g.ID)
		if err != nil {
			writeJson(w, http.StatusInternalServerError, nil, errors.New("задача не найдена"))
			return
		}

		writeJson(w, http.StatusNoContent, Id{}, nil)
		return
	}

	now := time.Now()
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	n, err := NextDate(now, g.Date, g.Repeat)
	if err != nil {
		writeJson(w, http.StatusBadRequest, nil, err)
		return
	}
	err = db.UpdateDate(n, g.ID)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, nil, err)
	}
	writeJson(w, http.StatusOK, Id{}, nil)
}

//fmt.Printf("%+v", g)
