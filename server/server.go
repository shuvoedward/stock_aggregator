package server

import (
	"log"
	"net/http"
)

func Serve(r http.Handler) error {
	srv := http.Server{
		Addr:     ":8080",
		Handler:  r,
		ErrorLog: &log.Logger{},
	}

	return srv.ListenAndServe()
}
