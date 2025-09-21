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
	Output interface{}
	Error  error
}

func GetTask(ctx *context.RuntimeContext, config *config.TaskConfig) Task {
	switch config.Type {
	case "PLATFORM":
		return NewPlatformTask(ctx.GetInputs())
	case "DOMAIN":
		return NewPlatformTask(ctx.GetInputs())
	case "REST":
		return NewRestTask(config.RestConfig)
	case "SWITCH":
		return NewSwitchTask()
	default:
		panic(fmt.Errorf("error unknown task type: %s", config.Type))
	}
}
