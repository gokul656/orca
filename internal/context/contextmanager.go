package context

import (
	"github.com/google/uuid"
)

type RuntimeContext struct {
	CurrNesting int
	taskId      string
	outputs     map[string]interface{}
	input       map[string]interface{} // bound to task
	request     map[string]interface{} // bound to api
}

func NewRuntimeContext(request map[string]interface{}) *RuntimeContext {
	return &RuntimeContext{
		CurrNesting: 0,
		taskId:      uuid.NewString(),
		input:       make(map[string]interface{}),
		outputs:     make(map[string]interface{}),
		request:     request,
	}
}

func (ctx *RuntimeContext) AddResult(methodName string, result interface{}) {
	ctx.outputs[methodName] = result
}

func (ctx *RuntimeContext) GetResult(methodName string) interface{} {
	return ctx.outputs[methodName]
}

func (ctx *RuntimeContext) ParseExpr(expression string) interface{} {
	res, err := parseExpr(expression, *ctx)
	if err != nil {
		panic(err)
	}

	return res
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
