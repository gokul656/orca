package context

import (
	"encoding/json"
	"fmt"

	"github.com/oliveagle/jsonpath"
)

func parseExpr(expression string, env RuntimeContext) (interface{}, error) {
	res, err := jsonpath.JsonPathLookup(env.outputs, expression)
	if err == nil {
		return res, nil
	}

	// Fallback: try request
	res, err = jsonpath.JsonPathLookup(env.request, expression)
	if err == nil {
		return res, nil
	}

	b, _ := json.Marshal(env.outputs)
	fmt.Println(string(b))
	return nil, fmt.Errorf("expression %q not found in outputs or request: %v", expression, err)
}

func GenerateInputs(inputs map[string]string, env RuntimeContext) interface{} {
	generated := make(map[string]interface{})
	for k, v := range inputs {
		res, err := parseExpr(v, env)
		if err != nil {
			panic(fmt.Errorf("unable to generate inputs for : %s", err))
		}

		generated[k] = res
	}

	return generated
}
