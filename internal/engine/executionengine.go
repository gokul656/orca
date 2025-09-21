package engine

import (
	"fmt"
	"log"

	"github.com/gokul656/orca/internal/config"
	"github.com/gokul656/orca/internal/context"
	"github.com/gokul656/orca/internal/task"
)

type ExecutionEngine struct {
	Registry   *config.ServiceRegistry
	maxNesting int
}

func NewExecutionEngine(registry *config.ServiceRegistry) *ExecutionEngine {
	fmt.Printf("registry: %v\n", registry)
	return &ExecutionEngine{
		Registry:   registry,
		maxNesting: 2,
	}
}

func (e *ExecutionEngine) Execute(ctx *context.RuntimeContext, taskGroupConfig *config.TaskGroupConfig) (interface{}, error) {
	log.Printf("started workflow: %s", taskGroupConfig.Name)

	// TODO: Check whether we can do a dry-run before execution
	for _, taskConfig := range taskGroupConfig.Tasks {
		e.execute(ctx, taskConfig)
	}

	return ctx.GetOutputs(), nil
}

func (e *ExecutionEngine) executeSubTask(ctx *context.RuntimeContext, taskConfig *config.TaskConfig) {
	if taskConfig.Type == "SWITCH" {
		if !e.checkNestable(ctx) {
			panic("error max nesting achieved")
		}
		e.incrementNesting(ctx)

		result := ctx.ParseExpr(taskConfig.Input["switchCaseValue"]).(string)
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
	task := task.GetTask(ctx, e.Registry, taskConfig)
	result := task.Execute(ctx)
	if result.Error != nil {
		panic(result.Error)
	}

	ctx.AddResult(taskConfig.Name, result.Output)
	e.executeSubTask(ctx, taskConfig)
}

func (e *ExecutionEngine) incrementNesting(ctx *context.RuntimeContext) {
	ctx.CurrNesting++
}

func (e *ExecutionEngine) checkNestable(ctx *context.RuntimeContext) bool {
	return ctx.CurrNesting < e.maxNesting
}
