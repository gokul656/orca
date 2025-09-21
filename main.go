package main

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/gokul656/orca/internal/config"
	"github.com/gokul656/orca/internal/context"
	"github.com/gokul656/orca/internal/engine"
)

//go:embed example/sample_workflow.json
var buffer []byte

func main() {

	taskGroupConfig := &config.TaskGroupConfig{}
	_ = json.Unmarshal(buffer, taskGroupConfig)

	context := context.NewRuntimeContext()
	engine := engine.NewExecutionEngine()

	fmt.Println(engine.Execute(context, taskGroupConfig))
}
