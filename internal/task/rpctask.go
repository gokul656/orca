package task

import (
	"context"
	"errors"
	"time"

	"github.com/gokul656/orca/internal/config"
	ctx "github.com/gokul656/orca/internal/context"
	"github.com/gokul656/orca/internal/infra"
	"github.com/gokul656/orca/internal/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

type RpcTask struct {
	pool        *infra.GrpcPool
	name        string
	ExecutedFor string // identifier for domain/platform
	config      *config.RPCConfig
	inputs      interface{}
}

func NewRpcTask(name string, pool *infra.GrpcPool, config *config.RPCConfig, input interface{}) *RpcTask {
	return &RpcTask{
		pool:   pool,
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

	conn, err := t.pool.GetOrCreate(t.config.URL) // Don't close the connection
	if err != nil {
		result.Error = err
		return
	}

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

	time.Sleep(2 * time.Second)
	result.Output = resp.GetResult().AsMap()
	return
}
