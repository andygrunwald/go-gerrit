//go:build integration

// Package integration_test runs go-gerrit against a real Gerrit server.
// See CONTRIBUTING.md for how to start it and which data it contains.
package integration_test

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/andygrunwald/go-gerrit"
)

// serverURL is the address of the server started by "make gerrit-up".
var serverURL = "http://localhost:" + cmp.Or(os.Getenv("GERRIT_PORT"), "8080") + "/"

// newClient returns a client that is logged in as the given user of the test server.
func newClient(t *testing.T, username string) *gerrit.Client {
	t.Helper()

	client, err := gerrit.NewClient(context.Background(), serverURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	client.Authentication.SetBasicAuth(username, "secret")
	return client
}

// uniqueName allows tests to run several times on the same server.
func uniqueName(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}
