package task

import (
	"fmt"

	"github.com/gokul656/orca/internal/config"
	"github.com/gokul656/orca/internal/context"
)

type Task interface {
	GetName() string
	Execute(ctx *context.RuntimeContext, taskConfig map[string]interface{}) TaskResult
}

type TaskResult struct {
	Output interface{} `json:"output,omitempty"`
	Error  error       `json:"error,omitempty"`
}

func GetTask(ctx *context.RuntimeContext, config *config.TaskConfig) Task {
	fmt.Printf("executing task: %v\n", config.Name)
	inputs := context.GenerateInputs(config.Input, *ctx)

	switch config.Type {
	case "PLATFORM":
		return NewPlatformTask(inputs)
	case "DOMAIN":
		return NewPlatformTask(inputs)
	case "REST":
		return NewRestTask(config.RestConfig)
	case "SWITCH":
		return NewSwitchTask()
	default:
		panic(fmt.Errorf("error unknown task type: %s", config.Type))
	}
}
