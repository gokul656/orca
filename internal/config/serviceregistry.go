package config

type ServiceConfiguration struct {
	BaseURL        string            `json:"baseUrl"`
	Headers        map[string]string `json:"headers"`
	TimeoutSeconds int               `json:"timeoutSeconds"`
}

type ServiceRegistry struct {
	Services map[string]*ServiceConfiguration
}

func NewServiceRegistry(services map[string]*ServiceConfiguration) *ServiceRegistry {
	return &ServiceRegistry{
		Services: services,
	}
}

func (s *ServiceRegistry) GetServiceConfiguration(name string) *ServiceConfiguration {
	return s.Services[name]
}
