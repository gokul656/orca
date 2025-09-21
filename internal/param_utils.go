package utils

import (
	"fmt"

	"github.com/gokul656/orca/internal/config"
	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/checker/decls"
)

type ParamUtils struct {
	celEnv *cel.Env
}

func PrepareResponse(runtimeContext map[string]interface{}, taskConfig *config.TaskConfig, result map[string]interface{}) {
	fmt.Printf("Preparing response for task: %s\n", taskConfig.Name)
	output := map[string]interface{}{
		"output": result,
	}
	runtimeContext[taskConfig.Name] = output
	fmt.Printf("Response prepared for task: %s\n", taskConfig.Name)
}

func LookupUsingMapper(runtimeContext map[string]interface{}, expr string) (interface{}, error) {
	fmt.Printf("Executing expression: %s\n", expr)
	env, err := cel.NewEnv(
		cel.Declarations(
			decls.NewVar("ctx", decls.NewMapType(decls.String, decls.Dyn)),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create CEL env: %w", err)
	}

	// Parse and check expression
	ast, issues := env.Compile(expr)
	if issues != nil && issues.Err() != nil {
		return nil, fmt.Errorf("compile error: %w", issues.Err())
	}

	// Prepare input
	input := map[string]interface{}{
		"ctx": runtimeContext,
	}

	// Evaluate
	prg, err := env.Program(ast)
	if err != nil {
		return nil, fmt.Errorf("program error: %w", err)
	}

	out, _, err := prg.Eval(input)
	if err != nil {
		return nil, fmt.Errorf("eval error: %w", err)
	}
	fmt.Printf("Script execution completed\n")
	return out.Value(), nil
}

func PrepareRequest(runtimeContext map[string]interface{}, requestMapper map[string]string) map[string]interface{} {
	fmt.Printf("Preparing input with %d mappings\n", len(requestMapper))
	preparedRequest := make(map[string]interface{})
	for key, expr := range requestMapper {
		mappedRequest, err := LookupUsingMapper(runtimeContext, expr)
		if err != nil {
			// Handle error as needed
			panic(err)
		}
		preparedRequest[key] = mappedRequest
	}
	fmt.Printf("Request prepared with %d parameters\n", len(preparedRequest))
	return preparedRequest
}
