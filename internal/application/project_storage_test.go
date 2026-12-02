package application

import (
	"awesomeProject/internal/config"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestProjectMetadataCannotBeSearchedOrTransferred(t *testing.T) {
	s, _ := workspaceService(t)
	status, err := s.SaveProject(config.Project{Name: "P", LocalRoot: t.TempDir(), Connections: []config.ProjectConnection{workspaceConnection("server")}})
	if err != nil {
		t.Fatal(err)
	}
	p := status.Settings.Projects[0]
	p.ExcludeDotDirectories = false
	if _, err := s.SaveProject(p); err != nil {
		t.Fatal(err)
	}
	found, err := s.SearchProjectFiles(context.Background(), p.ID, "json")
	if err != nil || len(found.Files) != 0 {
		t.Fatalf("metadata searched: %+v %v", found, err)
	}
	if _, err := s.PreviewTransfer("upload", config.ProjectDirectory+"/project.json"); err == nil {
		t.Fatal("metadata upload allowed")
	}
	if _, err := s.PreviewTransfer("download", config.ProjectDirectory+"/workspace.json"); err == nil {
		t.Fatal("metadata overwrite allowed")
	}
	entries, err := s.ListProjectLocal(".")
	if err != nil || len(entries) != 0 {
		t.Fatalf("metadata listed: %+v %v", entries, err)
	}
	other, _ := workspaceService(t)
	if err := os.Remove(filepath.Join(p.LocalRoot, config.ProjectDirectory, "workspace.json")); err != nil {
		t.Fatal(err)
	}
	reopened, err := other.SaveProject(config.Project{Name: "placeholder", LocalRoot: p.LocalRoot})
	if err != nil || reopened.Settings.Projects[0].ID != p.ID || len(reopened.Settings.Projects[0].Connections) != 1 {
		t.Fatalf("existing project not reopened: %+v %v", reopened, err)
	}
	if reopened.Settings.Projects[0].Connections[0].Connection.User != "" {
		t.Fatal("personal username copied from portable settings")
	}
	if reopened.Settings.Projects[0].ExcludeDotDirectories {
		t.Fatal("opening changed portable search settings")
	}
}

func TestReattachMovedProjectLoadsItsConnections(t *testing.T) {
	service, exe := workspaceService(t)
	root := t.TempDir()
	status, err := service.SaveProject(config.Project{Name: "P", LocalRoot: root, Connections: []config.ProjectConnection{workspaceConnection("server")}})
	if err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(root, destination); err != nil {
		t.Fatal(err)
	}
	restarted, err := New(exe)
	if err != nil {
		t.Fatal(err)
	}
	stub := restarted.Status().Settings.Projects[0]
	stub.LocalRoot = destination
	restored, err := restarted.SaveProject(stub)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Settings.Projects[0].Connections) != 1 || restored.Settings.Projects[0].ID != status.Settings.ActiveProjectID {
		t.Fatal("reattaching lost project settings")
	}
}
