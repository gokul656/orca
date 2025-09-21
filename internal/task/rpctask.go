package task

import (
	"context"
	"time"

	"github.com/gokul656/orca/internal/config"
	ctx "github.com/gokul656/orca/internal/context"
	"github.com/gokul656/orca/internal/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/structpb"
)

type RpcTask struct {
	ExecutedFor string // identifier for domain/platform
	config      *config.RPCConfig
	inputs      interface{}
}

func NewRpcTask(config *config.RPCConfig, input interface{}) *RpcTask {
	return &RpcTask{
		inputs: input,
		config: config,
	}
}

func (t *RpcTask) GetName() string {
	return "RPC"
}

func (t *RpcTask) Execute(ctx *ctx.RuntimeContext) TaskResult {
	dataMap, ok := t.inputs.(map[string]interface{})
	if !ok {
		panic("fallback for invalid input type")
	}

	structData, err := structpb.NewStruct(dataMap)
	if err != nil {
		panic(err)
	}

	conn, err := grpc.NewClient(t.config.URL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	client := proto.NewTaskServiceClient(conn)
	req := &proto.TaskRequest{
		Method: "some",
		Data:   structData,
	}

	grpcCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.ExecuteTask(grpcCtx, req)
	if err != nil {
		panic(err)
	}

	return TaskResult{
		Output: resp.GetResult().AsMap(),
		Error:  nil,
	}
}
