package task

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gokul656/orca/internal/config"
	"github.com/gokul656/orca/internal/context"
)

type RestTask struct {
	ExecutedFor string // identifier for domain/platform
	config      *config.RestConfig
	inputs      interface{}
}

func NewRestTask(config *config.RestConfig, input interface{}) *RestTask {
	return &RestTask{
		inputs: input,
		config: config,
	}
}

func (t *RestTask) GetName() string {
	return "REST"
}

func (t *RestTask) Execute(ctx *context.RuntimeContext) TaskResult {
	time.Sleep(time.Second * 1)
	// _, _ = DoRequest(t.config)
	return TaskResult{
		Output: map[string]interface{}{
			"output": "success result",
			"result": "PEP_WF_A_REF2CIP",
		},
		Error: nil,
	}
}

func DoRequest(cfg *config.RestConfig) (interface{}, error) {
	var bodyReader io.Reader
	if cfg.Body != nil {
		jsonBody, err := json.Marshal(cfg.Body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(cfg.Method, cfg.URL, bodyReader)
	if err != nil {
		return nil, err
	}

	// TODO: add headers
	// for k, v := range cfg.Headers {
	// 	req.Header.Set(k, v)
	// }

	// Default to JSON for POST/PUT
	if cfg.Method == http.MethodPost || cfg.Method == http.MethodPut {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{
		Timeout: time.Duration(cfg.TimeoutSecs) * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read and decode response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, errors.New("non-2xx response: " + resp.Status)
	}
	var result interface{}
	if len(respBody) > 0 {
		if err := json.Unmarshal(respBody, &result); err != nil {
			return nil, err
		}
	}

	return result, nil
}
