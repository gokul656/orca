package task

import (
	"fmt"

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

func GetTask(name string, ctx *context.RuntimeContext) Task {
	switch name {
	case "PLATFORM":
		return NewPlatformTask(ctx.GetInputs())
	case "DOMAIN":
		return NewPlatformTask(ctx.GetInputs())
	case "SWITCH":
		return NewSwitchTask()
	default:
		panic(fmt.Errorf("error unknown task type: %s", name))
	}
}
