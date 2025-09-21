package task

import (
	"github.com/gokul656/orca/internal/context"
)

type PlatformTask struct {
	inputs map[string]interface{}
}

func NewPlatformTask(inputs map[string]interface{}) *PlatformTask {
	return &PlatformTask{
		inputs: inputs,
	}
}

func (t *PlatformTask) GetName() string {
	return "PLATFORM"
}

func (t *PlatformTask) Execute(ctx *context.RuntimeContext, taskConfig map[string]interface{}) TaskResult {
	return TaskResult{
		Output: "success result",
		Error:  nil,
	}
}
