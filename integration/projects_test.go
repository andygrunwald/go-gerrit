//go:build integration

package integration_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/andygrunwald/go-gerrit"
)

func TestProjects_ListProjects(t *testing.T) {
	projects, _, err := newClient(t, "admin").Projects.ListProjects(context.Background(),
		&gerrit.ProjectOptions{Description: true})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := (*projects)["playground"].Description, "Project for integration tests"; got != want {
		t.Errorf("Description = %q, want %q", got, want)
	}
	if _, ok := (*projects)["webhooks"]; !ok {
		t.Errorf("webhooks is missing in %v", *projects)
	}
}

func TestProjects_GetConfig(t *testing.T) {
	config, _, err := newClient(t, "maintainer").Projects.GetConfig(context.Background(), "playground")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := config.Description, "Project for integration tests"; got != want {
		t.Errorf("Description = %q, want %q", got, want)
	}
}

func TestProjects_GetTag(t *testing.T) {
	tag, _, err := newClient(t, "admin").Projects.GetTag(context.Background(), "playground", "v1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if tag.Ref != "refs/tags/v1.0.0" || tag.Tagger.Name != "Mary Maintainer" {
		t.Errorf("GetTag = %+v, want v1.0.0 by Mary Maintainer", tag)
	}
}

func TestProjects_Branches(t *testing.T) {
	ctx := context.Background()
	client := newClient(t, "admin")
	branch := uniqueName("branch")

	stable, _, err := client.Projects.GetBranch(ctx, "playground", "stable-1.0")
	if err != nil {
		t.Fatal(err)
	}
	created, _, err := client.Projects.CreateBranch(ctx, "playground", branch,
		&gerrit.BranchInput{Revision: "stable-1.0"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Revision != stable.Revision {
		t.Errorf("Revision = %q, want %q", created.Revision, stable.Revision)
	}
	if _, err := client.Projects.DeleteBranch(ctx, "playground", branch); err != nil {
		t.Fatal(err)
	}
	_, resp, err := client.Projects.GetBranch(ctx, "playground", branch)
	if err == nil || resp.StatusCode != http.StatusNotFound {
		t.Errorf("GetBranch after DeleteBranch: err = %v, want 404", err)
	}
}

func TestProjects_CreateProject(t *testing.T) {
	ctx := context.Background()
	client := newClient(t, "admin")
	name := uniqueName("project")

	if _, _, err := client.Projects.CreateProject(ctx, name,
		&gerrit.ProjectInput{Description: "Created by a test", CreateEmptyCommit: true}); err != nil {
		t.Fatal(err)
	}
	project, _, err := client.Projects.GetProject(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	if project.Description != "Created by a test" {
		t.Errorf("Description = %q, want %q", project.Description, "Created by a test")
	}
}
