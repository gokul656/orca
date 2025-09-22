package config

type TaskGroupConfig struct {
	Name      string        `json:"name"`
	StartTask string        `json:"startTask"`
	Tasks     []*TaskConfig `json:"tasks"`
	DataLoad  []string      `json:"dataLoad"`
}

type TaskConfig struct {
	Name          string                   `json:"name"`  // method to be executed
	Label         string                   `json:"label"` // reference name for managing mutliple outputs ( must be unique )
	Type          string                   `json:"type"`
	Description   string                   `json:"description"`
	Config        map[string]interface{}   `json:"config"`
	IsAsync       bool                     `json:"isAsync"`
	DataLoad      []string                 `json:"dataLoad"`
	DecisionCases map[string][]*TaskConfig `json:"decisionCases"`
	Input         map[string]string        `json:"input"`

	RestConfig   *RestConfig   `json:"restConfig"`
	RPCConfig    *RPCConfig    `json:"rpcConfig"`
	DomainConfig *DomainConfig `json:"domainConfig"`
}

type RestConfig struct {
	URL         string      `json:"url,omitempty"`
	Method      string      `json:"method,omitempty"`
	Headers     []string    `json:"headers,omitempty"`
	Body        interface{} `json:"body,omitempty"`         // can be nil or any struct/map for JSON body
	TimeoutSecs int         `json:"timeout_secs,omitempty"` // in seconds
}

type RPCConfig struct {
	URL     string   `json:"url"`
	Headers []string `json:"headers"`
}

type DomainConfig struct {
	Name string `json:"name"`
}
