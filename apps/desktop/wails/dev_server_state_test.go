package main

import "testing"

func TestRunningDevServer(t *testing.T) {
	ws := NewWorkspaceService()
	app := &App{demoService: NewDemoService(ws), conformanceServer: NewConformanceServerService(ws), contractServer: NewContractServerService(ws)}

	if got := app.RunningDevServer(); got != (DevServerState{}) {
		t.Fatalf("nothing started, got %+v", got)
	}

	res := app.contractServer.OpenWorkspace()
	if res.Error != "" {
		t.Fatal(res.Error)
	}
	defer app.contractServer.Stop()
	want := DevServerState{Kind: "contract", Port: res.Port, WorkspacePath: res.WorkspacePath}
	if got := app.RunningDevServer(); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	app.contractServer.Stop()
	if got := app.RunningDevServer(); got != (DevServerState{}) {
		t.Fatalf("stopped, got %+v", got)
	}
}
