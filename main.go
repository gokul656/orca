package main

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/gokul656/orca/internal/config"
	"github.com/gokul656/orca/internal/context"
	"github.com/gokul656/orca/internal/engine"
)

//go:embed test/sample_workflow.json
var buffer []byte

func main() {

	taskGroupConfig := &config.TaskGroupConfig{}
	_ = json.Unmarshal(buffer, taskGroupConfig)

	context := context.NewRuntimeContext(map[string]interface{}{
		"caseId": "CASE_1234",
	})
	engine := engine.NewExecutionEngine()

	fmt.Println(engine.Execute(context, taskGroupConfig))
}
