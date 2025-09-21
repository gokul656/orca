package main

import (
	_ "embed"
	"log"
	"net/http"
	"runtime"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/gokul656/orca/internal/api"
	"github.com/gokul656/orca/internal/config"
	"github.com/gokul656/orca/internal/engine"
	"gopkg.in/yaml.v2"
)

//go:embed service_config.yaml
var serviceConfig []byte

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	registry := loadServiceRegistry()
	engine := engine.NewExecutionEngine(registry)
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

func loadServiceRegistry() *config.ServiceRegistry {
	var services *config.Services
	err := yaml.Unmarshal(serviceConfig, &services)
	if err != nil {
		panic(err)
	}

	return config.NewServiceRegistry(services)
}
