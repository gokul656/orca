package config

type TaskGroupConfig struct {
	Name      string        `json:"name"`
	StartTask string        `json:"startTask"`
	Tasks     []*TaskConfig `json:"tasks"`
	DataLoad  []string      `json:"dataLoad"`
}

type TaskConfig struct {
	Name          string                   `json:"name"`
	Label         string                   `json:"label"`
	Type          string                   `json:"type"`
	Description   string                   `json:"description"`
	Config        map[string]interface{}   `json:"config"`
	IsAsync       bool                     `json:"isAsync"`
	DataLoad      []string                 `json:"dataLoad"`
	DecisionCases map[string][]*TaskConfig `json:"decisionCases"`
	Input         map[string]string        `json:"input"`

	RestConfig   *RestConfig   `json:"restConfig"`
	DomainConfig *DomainConfig `json:"domainConfig"`
}

type RestConfig struct {
	URL         string
	Method      string
	Headers     map[string]string
	Body        interface{} // can be nil or any struct/map for JSON body
	TimeoutSecs int         // in seconds
}

type DomainConfig struct {
	Name string `json:"name"`
}
