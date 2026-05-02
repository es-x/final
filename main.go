package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/es-x/final/pkg/db"
	"github.com/es-x/final/pkg/server"
)

func main() {

	err := db.Init(db.BaseFile())
	if err != nil {
		fmt.Println(err)
	}

	logger := log.New(os.Stdout, `serv`, log.LstdFlags|log.Lshortfile)

	mux := http.NewServeMux()

	server.Run(mux)
	s := server.NewServer(logger, mux)

	err = s.HttpServer.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
