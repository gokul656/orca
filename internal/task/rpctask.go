package task

import (
	"context"
	"errors"
	"time"

	"github.com/gokul656/orca/internal/config"
	ctx "github.com/gokul656/orca/internal/context"
	"github.com/gokul656/orca/internal/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/structpb"
)

type RpcTask struct {
	name        string
	ExecutedFor string // identifier for domain/platform
	config      *config.RPCConfig
	inputs      interface{}
}

func NewRpcTask(name string, config *config.RPCConfig, input interface{}) *RpcTask {
	return &RpcTask{
		name:   name,
		inputs: input,
		config: config,
	}
}

func (t *RpcTask) GetName() string {
	return "RPC"
}

func (t *RpcTask) Execute(ctx *ctx.RuntimeContext) (result TaskResult) {
	result = TaskResult{
		Output: nil,
	}

	dataMap, ok := t.inputs.(map[string]interface{})
	if !ok {
		result.Error = errors.New("fallback for invalid input type")
		return
	}

	structData, err := structpb.NewStruct(dataMap)
	if err != nil {
		result.Error = err
		return
	}

	conn, err := grpc.NewClient(t.config.URL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		result.Error = err
		return
	}
	defer conn.Close()

	client := proto.NewTaskServiceClient(conn)
	req := &proto.TaskRequest{
		Method: t.name,
		Data:   structData,
	}

	grpcCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.ExecuteTask(grpcCtx, req)
	if err != nil {
		result.Error = err
		return
	}

	result.Output = resp.GetResult().AsMap()
	return
}
