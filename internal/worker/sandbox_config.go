package worker

// SandboxConfig holds CubeSandbox connection settings.
// Used by NewSandboxWorker to create a SandboxFactory.
type SandboxConfig struct {
	APIURL     string
	APIKey     string
	TemplateID string
}
