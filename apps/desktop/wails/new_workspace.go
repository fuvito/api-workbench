package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/projectconfig"
	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/fuvito/api-workbench/packages/core/scaffold"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// NewWorkspaceIO is the folder a new workspace gets, or why it cannot be made.
type NewWorkspaceIO struct {
	Folder string `json:"folder"`
	// NotEmpty is set for a folder that already holds something.
	NotEmpty bool   `json:"notEmpty,omitempty"`
	Error    string `json:"error,omitempty"`
}

// NewWorkspaceLocation is the parent folder a new workspace is offered: the one used last, else the
// home folder.
func (w *WorkspaceService) NewWorkspaceLocation() string {
	if info, err := os.Stat(w.lastLocation); w.lastLocation != "" && err == nil && info.IsDir() {
		return w.lastLocation
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

// PickWorkspaceLocation opens a folder dialog; empty when cancelled.
func (w *WorkspaceService) PickWorkspaceLocation() (string, error) {
	return runtime.OpenDirectoryDialog(w.ctx, runtime.OpenDialogOptions{Title: "Where to create the workspace", CanCreateDirectories: true})
}

// WorkspaceFolder says which folder a workspace called name would get under location. It writes nothing.
func (w *WorkspaceService) WorkspaceFolder(location, name string) NewWorkspaceIO {
	location = strings.TrimSpace(location)
	if location != "" {
		location = filepath.Clean(location)
	}
	folder, err := scaffold.NewFolder(location, name)
	if err != nil {
		return NewWorkspaceIO{Error: err.Error()}
	}
	notEmpty, err := scaffold.HasContent(folder)
	if err != nil {
		return NewWorkspaceIO{Folder: folder, Error: err.Error()}
	}
	return NewWorkspaceIO{Folder: folder, NotEmpty: notEmpty}
}

// CreateWorkspace makes the folder of a new empty workspace with the starter files. It does not
// open it: opening is the same step as for any other folder.
func (w *WorkspaceService) CreateWorkspace(location, name, description string) NewWorkspaceIO {
	out := w.WorkspaceFolder(location, name)
	if out.Error != "" {
		return out
	}
	if out.NotEmpty {
		out.Error = fmt.Sprintf("%s is not empty: use Open Workspace for it, or choose another name", out.Folder)
		return out
	}
	if err := os.MkdirAll(out.Folder, 0o755); err != nil {
		out.Error = err.Error()
		return out
	}
	if err := createExampleWorkspace(out.Folder); err != nil {
		log.Printf("creating example workspace: %v", err)
	}
	if err := projectconfig.SetDescription(out.Folder, description); err != nil {
		out.Error = redact.Credentials(err.Error())
		return out
	}
	w.chooseLocalEnvironment(out.Folder)
	w.rememberLocation(out.Folder)
	return out
}

// chooseLocalEnvironment makes the environment a new workspace is made with the one it opens with,
// unless one was already chosen: without it the first request has no {{baseUrl}} and is not sent.
func (w *WorkspaceService) chooseLocalEnvironment(folder string) {
	if _, chosen := w.workspaceEnvs[folder]; chosen {
		return
	}
	if w.workspaceEnvs == nil {
		w.workspaceEnvs = map[string]string{}
	}
	w.workspaceEnvs[folder] = filepath.Join("environments", "local.yaml")
}

func (w *WorkspaceService) rememberLocation(folder string) {
	w.lastLocation = filepath.Dir(folder)
	w.persistConfig()
}

// GetWorkspaceDescriptions reads the descriptions of the given workspace folders. A folder without
// one, or whose project file cannot be read, is left out.
func (w *WorkspaceService) GetWorkspaceDescriptions(folders []string) map[string]string {
	out := map[string]string{}
	for _, folder := range folders {
		path, err := projectconfig.InFolder(folder)
		if err != nil || path == "" {
			continue
		}
		if cfg, err := projectconfig.Load(path); err == nil && cfg.Description != "" {
			out[folder] = cfg.Description
		}
	}
	return out
}

// SetWorkspaceDescription changes the description of the open workspace; empty removes it. It
// returns why it could not, or "".
func (w *WorkspaceService) SetWorkspaceDescription(description string) string {
	if w.workspacePath == "" {
		return "open a workspace first"
	}
	if err := projectconfig.SetDescription(w.workspacePath, description); err != nil {
		return redact.Credentials(err.Error())
	}
	return ""
}
