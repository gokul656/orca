package task

import (
	"time"

	"github.com/gokul656/orca/internal/context"
)

type PlatformTask struct {
	inputs interface{}
}

func NewPlatformTask(inputs interface{}) *PlatformTask {
	return &PlatformTask{
		inputs: inputs,
	}
}

func (t *PlatformTask) GetName() string {
	return "PLATFORM"
}

func (t *PlatformTask) Execute(ctx *context.RuntimeContext, taskConfig map[string]interface{}) TaskResult {
	time.Sleep(time.Second * 1)
	return TaskResult{
		Output: map[string]interface{}{
			"output": "success result",
		},
		Error: nil,
	}
}
