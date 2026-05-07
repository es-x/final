package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/es-x/final/pkg/db"
)

type Id struct {
	Id    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func writeJson(w http.ResponseWriter, status int, data any, err error) {
	w.Header().Set("Content-Type", "application/json")

	if err != nil {
		resp := Id{
			Error: err.Error(),
		}
		w.WriteHeader(status)
		err = json.NewEncoder(w).Encode(resp)
		if err != nil {
			return
		}
		return
	}

	err = json.NewEncoder(w).Encode(data)
	if err != nil {
		return
	}
}

func checkDate(task *db.Task) error {
	now := time.Now()
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	// now, _ = time.Parse(layout, now.Format(layout))
	if strings.TrimSpace(task.Date) == "" || len(task.Date) == 0 {
		task.Date = now.Format(layout)
	}

	t, err := time.Parse(layout, task.Date)
	if err != nil {
		return errors.New("неверный формат даты")
	}

	if strings.TrimSpace(task.Date) == "" || len(task.Date) == 0 {
		task.Date = now.Format(layout)
	}

	next, err := NextDate(now, task.Date, task.Repeat)

	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			// если правила повторения нет, то берём сегодняшнее число
			task.Date = now.Format(layout)
		} else {
			// в противном случае, берём вычисленную ранее следующую дату
			task.Date = next
		}
	}
	return err
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var buf bytes.Buffer

	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err = json.Unmarshal(buf.Bytes(), &task); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(task.Title) == "" {
		writeJson(w, http.StatusBadRequest, nil, errors.New("не указан заголовок задачи"))
		return
	}

	err = checkDate(&task)
	if err != nil {
		writeJson(w, http.StatusBadRequest, nil, err)
		return
	}

	data, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, nil, err)
		return
	}

	d := strconv.FormatInt(data, 10)

	writeJson(w, http.StatusCreated, Id{Id: d}, nil)
}
