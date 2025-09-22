package task

import (
	"fmt"

	"github.com/gokul656/orca/internal/config"
	"github.com/gokul656/orca/internal/context"
	"github.com/gokul656/orca/internal/infra"
)

type Task interface {
	GetName() string
	Execute(ctx *context.RuntimeContext) TaskResult
}

type TaskResult struct {
	Output interface{} `json:"output,omitempty"`
	Error  error       `json:"error,omitempty"`
}

func GetTask(ctx *context.RuntimeContext, serviceRegistry *config.ServiceRegistry, rpcPool *infra.GrpcPool, taskConfig *config.TaskConfig) Task {
	fmt.Printf("executing task: %v\n", taskConfig.Name)
	inputs := context.GenerateInputs(taskConfig.Input, *ctx)

	switch taskConfig.Type {
	case "PLATFORM", "DOMAIN":
		serviceName := "platform"
		if taskConfig.Type != "PLATFORM" {
			serviceName = taskConfig.DomainConfig.Name
		}

		serviceConfig := serviceRegistry.GetServiceConfiguration(serviceName)
		if serviceConfig.RPCSupported {
			return NewRpcTask(taskConfig.Name, rpcPool, config.ToRPCConfig(serviceConfig), inputs)
		}

		return NewRestTask(config.ToRestConfig(serviceConfig), generatedPayload(taskConfig.Name, inputs))
	case "REST":
		return NewRestTask(taskConfig.RestConfig, inputs)
	case "RPC":
		return NewRpcTask(taskConfig.Name, rpcPool, taskConfig.RPCConfig, inputs)
	case "SWITCH":
		return NewSwitchTask()
	default:
		panic(fmt.Errorf("error unknown task type: %s", taskConfig.Type))
	}
}

func generatedPayload(method string, inputs interface{}) map[string]interface{} {
	return map[string]interface{}{
		"method": method,
		"data":   inputs,
	}
}
