package engine

import (
	"fmt"
	"log"
	"time"

	"github.com/failsafe-go/failsafe-go"
	"github.com/failsafe-go/failsafe-go/retrypolicy"
	"github.com/failsafe-go/failsafe-go/timeout"

	"github.com/gokul656/orca/internal/config"
	"github.com/gokul656/orca/internal/context"
	"github.com/gokul656/orca/internal/infra"
	"github.com/gokul656/orca/internal/task"
)

type ExecutionEngine struct {
	Registry   *config.ServiceRegistry
	RPCPool    *infra.GrpcPool
	maxNesting int
}

func NewExecutionEngine(registry *config.ServiceRegistry) *ExecutionEngine {
	fmt.Printf("registry: %v\n", registry)
	return &ExecutionEngine{
		RPCPool:    infra.NewRPCPool(),
		Registry:   registry,
		maxNesting: 2,
	}
}

func (e *ExecutionEngine) Execute(ctx *context.RuntimeContext, taskGroupConfig *config.TaskGroupConfig) (outputs interface{}, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Println("task failed :", r)
			err = fmt.Errorf("panic: %v", r)
			outputs = nil
		}
	}()

	log.Printf("started workflow: %s", taskGroupConfig.Name)

	// TODO: Check whether we can do a dry-run before execution
	for _, taskConfig := range taskGroupConfig.Tasks {
		e.execute(ctx, taskConfig)
	}

	outputs = ctx.GetOutputs()
	err = nil
	return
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
	task := task.GetTask(ctx, e.Registry, e.RPCPool, taskConfig)
	err := failsafe.Run(func() error {
		result := task.Execute(ctx)
		if result.Error != nil {
			return result.Error
		}

		ctx.AddResult(taskConfig.Label, result.Output)
		e.executeSubTask(ctx, taskConfig)

		return nil
	}, defaultRetryPolicy(), defaultTimeoutPolicy())

	if err != nil {
		panic(fmt.Errorf("task failed after retries: %s - %v", taskConfig.Name, err))
	}
}

func (e *ExecutionEngine) incrementNesting(ctx *context.RuntimeContext) {
	ctx.CurrNesting++
}

func (e *ExecutionEngine) checkNestable(ctx *context.RuntimeContext) bool {
	return ctx.CurrNesting < e.maxNesting
}

// TODO: buildRetryPolicyFromTaskConfig

func defaultRetryPolicy() retrypolicy.RetryPolicy[any] {
	return retrypolicy.NewBuilder[any]().
		WithMaxAttempts(3).
		WithDelay(time.Second * 1).
		WithMaxRetries(3).
		OnRetry(func(ee failsafe.ExecutionEvent[any]) {
			log.Printf("Retrying attempt #%d for task: error=%v", ee.Executions(), ee.LastError())
		}).
		Build()
}

func defaultTimeoutPolicy() timeout.Timeout[any] {
	return timeout.NewBuilder[any](3 * time.Second).
		OnTimeoutExceeded(func(e failsafe.ExecutionDoneEvent[any]) {
			log.Printf("timeout exceeded for task #%d for task: error=%v", e.Executions(), e.Error)
		}).
		Build()
}
