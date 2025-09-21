package context

import "github.com/google/uuid"

type RuntimeContext struct {
	taskId  string
	outputs map[string]interface{}
	input   map[string]interface{}
}

func NewRuntimeContext() *RuntimeContext {
	return &RuntimeContext{
		taskId:  uuid.NewString(),
		input:   make(map[string]interface{}),
		outputs: make(map[string]interface{}),
	}
}

func (ctx *RuntimeContext) AddResult(methodName string, result interface{}) {
	ctx.outputs[methodName] = result
}

func (ctx *RuntimeContext) GetResult(methodName string) interface{} {
	return ctx.outputs[methodName]
}

func (ctx *RuntimeContext) ParseExpr(expression string) (string, interface{}) {
	return parseExpr(expression, ctx.outputs)
}

func (ctx *RuntimeContext) GetTaskId() string {
	return ctx.taskId
}

func (ctx *RuntimeContext) GetInputs() map[string]interface{} {
	return ctx.input
}

func (ctx *RuntimeContext) GetOutputs() map[string]interface{} {
	return ctx.outputs
}
