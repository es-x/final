package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/es-x/final/pkg/api"
)

type Server struct {
	Logger     log.Logger
	HttpServer *http.Server
}

func MainHandler(res http.ResponseWriter, req *http.Request) {
	webDir := "./web"
	_, err := os.Stat(webDir)
	if err != nil {
		http.Error(res, "ошибка при получении файла", http.StatusInternalServerError)
	}

	s := http.FileServer(http.Dir(webDir))
	s.ServeHTTP(res, req)
}

func NewServer(l *log.Logger, mux *http.ServeMux) *Server {

	mux.HandleFunc("/", MainHandler)

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	myServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      mux,
		ErrorLog:     l,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		Logger:     *l,
		HttpServer: myServer,
	}
}

func Run(mux *http.ServeMux) {
	api.Init(mux)
}
