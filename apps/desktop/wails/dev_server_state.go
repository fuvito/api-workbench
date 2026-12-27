package main

// DevServerState says which local server has its temporary workspace open; Kind is "" for none.
type DevServerState struct {
	Kind          string `json:"kind"`
	Port          int    `json:"port"`
	WorkspacePath string `json:"workspacePath"`
}

// RunningDevServer lets the page restore its Stop controls after it was reloaded: it holds what
// runs only in memory, while the server and its workspace live on here.
func (a *App) RunningDevServer() DevServerState {
	if d := a.demoService; d != nil {
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.server != nil {
			return DevServerState{Kind: "demo", Port: d.port, WorkspacePath: d.tempDir}
		}
	}
	if c := a.conformanceServer; c != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.tempDir != "" {
			return DevServerState{Kind: "conformance", Port: c.port, WorkspacePath: c.tempDir}
		}
	}
	if c := a.contractServer; c != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.tempDir != "" {
			return DevServerState{Kind: "contract", Port: c.port, WorkspacePath: c.tempDir}
		}
	}
	return DevServerState{}
}
