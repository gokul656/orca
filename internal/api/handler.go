package api

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"os"

	"github.com/gokul656/orca/internal/config"
	"github.com/gokul656/orca/internal/context"
	"github.com/gokul656/orca/internal/engine"
)

type Handler struct {
	Engine *engine.ExecutionEngine
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile("test/sample_workflow.json")
	if err != nil {
		w.Write([]byte(err.Error()))
	}

	taskGroupConfig := &config.TaskGroupConfig{}
	_ = json.Unmarshal(data, taskGroupConfig)

	context := context.NewRuntimeContext(map[string]interface{}{
		"caseId": "CASE_1234",
	})

	res, err := h.Engine.Execute(context, taskGroupConfig)
	if err != nil {
		w.Write([]byte(err.Error()))
	}

	b, _ := json.Marshal(res)
	w.Header().Add("Content-Type", "application/json")
	w.Write(b)
}
