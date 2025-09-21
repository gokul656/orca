package engine

import (
	"fmt"
	"log"

	"github.com/gokul656/orca/internal/config"
	"github.com/gokul656/orca/internal/context"
	"github.com/gokul656/orca/internal/task"
	"github.com/oliveagle/jsonpath"
)

type ExecutionEngine struct {
	maxNesting  int
	currNesting int
}

func NewExecutionEngine() *ExecutionEngine {
	return &ExecutionEngine{
		maxNesting:  2,
		currNesting: 0,
	}
}

func (e *ExecutionEngine) Execute(ctx *context.RuntimeContext, taskGroupConfig *config.TaskGroupConfig) (interface{}, error) {
	log.Printf("started workflow: %s", taskGroupConfig.Name)

	// TODO: Check whether we can do a dry-run before execution
	for _, taskConfig := range taskGroupConfig.Tasks {
		e.execute(ctx, taskConfig)
	}

	res, _ := jsonpath.JsonPathLookup(ctx.GetOutputs(), "$.platform_notify_user")
	fmt.Println(res)

	return ctx.GetOutputs(), nil
}

func (e *ExecutionEngine) executeSubTask(ctx *context.RuntimeContext, taskConfig *config.TaskConfig) {
	if taskConfig.Type == "SWITCH" {
		if !e.checkNestable() {
			panic("error max nesting achived")
		}
		e.incrementNesting()

		result := "DEFAULT"
		taskList, ok := taskConfig.DecisionCases[result]
		if !ok {
			taskList = taskConfig.DecisionCases["DEFAULT"]
		}

		for _, task := range taskList {
			e.execute(ctx, task)
		}
	}
}

func (e *ExecutionEngine) execute(ctx *context.RuntimeContext, taskConfig *config.TaskConfig) {
	task := task.GetTask(ctx, taskConfig)
	result := task.Execute(ctx, taskConfig.Config)
	if result.Error != nil {
		panic(result.Error)
	}

	ctx.AddResult(taskConfig.Name, result.Output)
	e.executeSubTask(ctx, taskConfig)
}

func (e *ExecutionEngine) incrementNesting() {
	e.currNesting++
}

func (e *ExecutionEngine) checkNestable() bool {
	return e.currNesting < e.maxNesting
}
