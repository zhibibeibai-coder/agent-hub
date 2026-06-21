package config

type WorkerSettings struct {
	Name            string `yaml:"name"`
	Type            string `yaml:"type"` // "goroutine" | "sandbox"
	ContractVersion string `yaml:"contract_version,omitempty"`
}
