package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateWorkspace(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := t.TempDir()
	w := NewWorkspaceService()

	out := w.CreateWorkspace(root, "shop", "Orders & payments")
	want := filepath.Join(root, "shop")
	if out.Error != "" || out.Folder != want {
		t.Fatalf("%+v", out)
	}
	if _, err := os.Stat(filepath.Join(want, "environments", "local.yaml")); err != nil {
		t.Error("the starter files are missing:", err)
	}
	if got := w.GetWorkspaceDescriptions([]string{want, root}); len(got) != 1 || got[want] != "Orders & payments" {
		t.Errorf("descriptions: %v", got)
	}
	if w.NewWorkspaceLocation() != root {
		t.Errorf("the location is not remembered: %q", w.NewWorkspaceLocation())
	}
	if w.GetWorkspacePath() != "" {
		t.Error("creating must not open: opening asks about unsaved work first")
	}
	if again := w.CreateWorkspace(root, "shop", ""); again.Error == "" || !again.NotEmpty {
		t.Errorf("a folder that is not empty is refused: %+v", again)
	}
	plain := w.CreateWorkspace(root, "plain", "")
	if _, err := os.Stat(filepath.Join(plain.Folder, "clrsig.yaml")); plain.Error != "" || err == nil {
		t.Errorf("no description, no project file: %+v %v", plain, err)
	}
	if bad := w.CreateWorkspace(root, "a/b", ""); bad.Error == "" {
		t.Error("a name with a separator is refused")
	}

	w.enterWorkspace(want)
	if env := w.GetActiveEnvironment(); env == nil || env.Path != filepath.Join(want, "environments", "local.yaml") {
		t.Errorf("a new workspace opens with its environment chosen, so its example request can be sent: %+v", env)
	}
	if msg := w.SetWorkspaceDescription("changed"); msg != "" {
		t.Fatal(msg)
	}
	if got := w.GetWorkspaceDescriptions([]string{want}); got[want] != "changed" {
		t.Errorf("not changed: %v", got)
	}
}
