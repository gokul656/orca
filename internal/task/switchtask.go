package task

import "github.com/gokul656/orca/internal/context"

type SwitchTask struct {
}

func NewSwitchTask() *SwitchTask {
	return &SwitchTask{}
}

func (t *SwitchTask) GetName() string {
	return "SWITCH"
}

func (t *SwitchTask) Execute(ctx *context.RuntimeContext, taskConfig map[string]interface{}) TaskResult {
	return TaskResult{
		Output: "success result",
		Error:  nil,
	}
}
