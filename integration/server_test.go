//go:build integration

package integration_test

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/andygrunwald/go-gerrit"
)

func TestAuthentication_CredentialsInURL(t *testing.T) {
	ctx := context.Background()

	client, err := gerrit.NewClient(ctx, strings.Replace(serverURL, "://", "://maintainer:secret@", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	account, _, err := client.Accounts.GetAccount(ctx, "self")
	if err != nil {
		t.Fatal(err)
	}
	if account.Username != "maintainer" {
		t.Errorf("Username = %q, want %q", account.Username, "maintainer")
	}
}

func TestAuthentication_WrongPassword(t *testing.T) {
	client := newClient(t, "maintainer")
	client.Authentication.SetBasicAuth("maintainer", "wrong")

	_, resp, err := client.Accounts.GetAccount(context.Background(), "self")
	if err == nil {
		t.Fatal("GetAccount returned no error")
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

func TestConfig_GetVersion(t *testing.T) {
	version, _, err := newClient(t, "admin").Config.GetVersion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// Image tags can have a suffix that is not part of the version, like 3.15.0-3
	want, _, _ := strings.Cut(os.Getenv("GERRIT_VERSION"), "-")
	if version == "" || !strings.HasPrefix(version, want) {
		t.Errorf("GetVersion = %q, want %q", version, want)
	}
}

func TestPlugins_ListPlugins(t *testing.T) {
	plugins, _, err := newClient(t, "admin").Plugins.ListPlugins(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := (*plugins)["gitiles"]; !ok {
		t.Errorf("gitiles is missing in %v", *plugins)
	}
}

func TestAccounts_GetAccount(t *testing.T) {
	account, _, err := newClient(t, "admin").Accounts.GetAccount(context.Background(), "contributor")
	if err != nil {
		t.Fatal(err)
	}
	if account.Name != "Carl Contributor" || account.Email != "contributor@example.com" {
		t.Errorf("GetAccount = %+v, want Carl Contributor", account)
	}
}

func TestGroups_ListGroupMembers(t *testing.T) {
	ctx := context.Background()
	client := newClient(t, "admin")

	groups, _, err := client.Groups.ListGroups(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	members, _, err := client.Groups.ListGroupMembers(ctx, (*groups)["maintainers"].ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(*members) != 1 || (*members)[0].Username != "maintainer" {
		t.Errorf("ListGroupMembers = %+v, want only maintainer", *members)
	}
}

func TestAccess_ListAccessRights(t *testing.T) {
	access, _, err := newClient(t, "admin").Access.ListAccessRights(context.Background(),
		&gerrit.ListAccessRightsOptions{Project: []string{"playground"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := (*access)["playground"].Local["refs/heads/*"].Permissions["push"]; !ok {
		t.Errorf("push permission is missing in %+v", (*access)["playground"].Local)
	}
}
