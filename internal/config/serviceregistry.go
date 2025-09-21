package config

import "fmt"

type Services struct {
	Services []*ServiceConfiguration `yaml:"services"`
}

type ServiceConfiguration struct {
	Name           string   `yaml:"name"`
	URL            string   `yaml:"url"`
	Headers        []string `yaml:"headers"`
	RPCSupported   bool     `yaml:"rpcSupported"`
	TimeoutSeconds int      `yaml:"timeoutSeconds"`
}

type ServiceRegistry struct {
	Registry map[string]*ServiceConfiguration
}

func NewServiceRegistry(services *Services) *ServiceRegistry {
	registry := make(map[string]*ServiceConfiguration, len(services.Services))
	for _, v := range services.Services {
		registry[v.Name] = v
	}

	return &ServiceRegistry{
		Registry: registry,
	}
}

func (s *ServiceRegistry) GetServiceConfiguration(name string) *ServiceConfiguration {
	config, ok := s.Registry[name]
	if !ok {
		panic(fmt.Errorf("service configuration not found: %s", name))
	}

	return config
}

func ToRestConfig(serviceConfig *ServiceConfiguration) *RestConfig {
	return &RestConfig{
		URL:         serviceConfig.URL,
		Method:      "POST",
		TimeoutSecs: serviceConfig.TimeoutSeconds,
	}
}

func ToRPCConfig(serviceConfig *ServiceConfiguration) *RPCConfig {
	return &RPCConfig{
		URL:     serviceConfig.URL,
		Headers: serviceConfig.Headers,
	}
}
