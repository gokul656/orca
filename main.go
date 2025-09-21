package main

import (
	_ "embed"
	"log"
	"net/http"
	"runtime"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/gokul656/orca/internal/api"
	"github.com/gokul656/orca/internal/engine"
)

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	engine := engine.NewExecutionEngine()
	handler := api.Handler{
		Engine: engine,
	}

	go func() {
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Post("/", handler.Handle)

	http.ListenAndServe(":3000", r)

}
