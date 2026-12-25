//go:build integration

package integration_test

import (
	"context"
	"testing"

	"github.com/andygrunwald/go-gerrit"
)

// importedChange is the first change of the webhooks plugin. It was merged in 2017.
const importedChange = "webhooks~104509"

func TestChanges_GetChangeDetail_Imported(t *testing.T) {
	change, _, err := newClient(t, "admin").Changes.GetChangeDetail(context.Background(), importedChange, nil)
	if err != nil {
		t.Fatal(err)
	}
	if change.Subject != "webhooks plugin, initial commit" || change.Status != "MERGED" {
		t.Errorf("GetChangeDetail = %q (%s), want the merged initial commit", change.Subject, change.Status)
	}
	if got, want := change.Owner.Name, "Test User 1003873"; got != want {
		t.Errorf("Owner = %q, want %q", got, want)
	}
	if got := maxVote(change, "Code-Review"); got != 2 {
		t.Errorf("Code-Review = %d, want 2", got)
	}
	if got := maxVote(change, "Verified"); got != 1 {
		t.Errorf("Verified = %d, want 1", got)
	}
}

func TestChanges_ListChangeComments_Imported(t *testing.T) {
	comments, _, err := newClient(t, "admin").Changes.ListChangeComments(context.Background(), importedChange)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range *comments {
		n += len(c)
	}
	if n != 52 {
		t.Errorf("ListChangeComments returned %d comments, want 52", n)
	}
}

func TestChanges_ListFiles_Imported(t *testing.T) {
	files, _, err := newClient(t, "admin").Changes.ListFiles(context.Background(), importedChange, "current", nil)
	if err != nil {
		t.Fatal(err)
	}
	if files["BUCK"].Status != "A" {
		t.Errorf("BUCK is not a new file in %v", files)
	}
}

// Queries with "=" and "+" have been reported as broken in
// https://github.com/andygrunwald/go-gerrit/issues/71
func TestChanges_QueryChanges_ByVote(t *testing.T) {
	opt := &gerrit.QueryChangeOptions{}
	opt.Query = []string{"project:webhooks label:Verified=-1"}
	opt.AdditionalFields = []string{"DETAILED_LABELS"}
	changes, _, err := newClient(t, "admin").Changes.QueryChanges(context.Background(), opt)
	if err != nil {
		t.Fatal(err)
	}
	if len(*changes) == 0 {
		t.Fatal("QueryChanges returned no changes")
	}
	for _, change := range *changes {
		found := false
		for _, vote := range change.Labels["Verified"].All {
			found = found || vote.Value == -1
		}
		if !found {
			t.Errorf("change %d has no Verified-1 vote", change.Number)
		}
	}
}

func TestChanges_QueryChanges_ByStatus(t *testing.T) {
	for query, want := range map[string]string{
		"is:open is:wip": "Add a license",
		"is:abandoned":   "Rewrite it in Rust",
		"topic:greeting": "Greet the user by name",
	} {
		opt := &gerrit.QueryChangeOptions{}
		opt.Query = []string{"project:playground owner:contributor " + query}
		changes, _, err := newClient(t, "admin").Changes.QueryChanges(context.Background(), opt)
		if err != nil {
			t.Fatal(err)
		}
		if len(*changes) != 1 || (*changes)[0].Subject != want {
			t.Errorf("%s: got %+v, want only %q", query, *changes, want)
		}
	}
}

func TestChanges_GetMergeable(t *testing.T) {
	for change, want := range map[string]bool{
		"playground~master~I0000000000000000000000000000000000000001": true,
		"playground~master~I0000000000000000000000000000000000000005": false,
	} {
		info, _, err := newClient(t, "maintainer").Changes.GetMergeable(context.Background(), change, "current", nil)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mergeable != want {
			t.Errorf("%s: Mergeable = %t, want %t", change, info.Mergeable, want)
		}
	}
}

func TestChanges_ReviewAndSubmit(t *testing.T) {
	ctx := context.Background()
	maintainer := newClient(t, "maintainer")
	id := createChange(t, "Change to submit")

	if _, _, err := maintainer.Changes.SetReview(ctx, id, "current", &gerrit.ReviewInput{
		Message: "Looks good",
		Labels:  map[string]int{"Code-Review": 2},
	}); err != nil {
		t.Fatal(err)
	}
	change, _, err := maintainer.Changes.SubmitChange(ctx, id, &gerrit.SubmitInput{})
	if err != nil {
		t.Fatal(err)
	}
	if change.Status != "MERGED" {
		t.Errorf("Status = %q, want MERGED", change.Status)
	}
}

func TestChanges_AbandonAndRestore(t *testing.T) {
	ctx := context.Background()
	client := newClient(t, "contributor")
	id := createChange(t, "Change to abandon")

	change, _, err := client.Changes.AbandonChange(ctx, id, &gerrit.AbandonInput{Message: "Not needed"})
	if err != nil {
		t.Fatal(err)
	}
	if change.Status != "ABANDONED" {
		t.Errorf("Status = %q, want ABANDONED", change.Status)
	}
	change, _, err = client.Changes.RestoreChange(ctx, id, &gerrit.RestoreInput{})
	if err != nil {
		t.Fatal(err)
	}
	if change.Status != "NEW" {
		t.Errorf("Status = %q, want NEW", change.Status)
	}
}

func TestChanges_Topic(t *testing.T) {
	ctx := context.Background()
	client := newClient(t, "contributor")
	id := createChange(t, "Change with a topic")

	if _, _, err := client.Changes.SetTopic(ctx, id, &gerrit.TopicInput{Topic: "test-topic"}); err != nil {
		t.Fatal(err)
	}
	topic, _, err := client.Changes.GetTopic(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if topic != "test-topic" {
		t.Errorf("GetTopic = %q, want %q", topic, "test-topic")
	}
}

// createChange creates an empty change in the playground project as contributor and returns its ID.
// Tests that change something use it, so that they don't influence each other.
func createChange(t *testing.T, subject string) string {
	t.Helper()

	change, _, err := newClient(t, "contributor").Changes.CreateChange(context.Background(), &gerrit.ChangeInput{
		Project: "playground",
		Branch:  "master",
		Subject: subject,
	})
	if err != nil {
		t.Fatal(err)
	}
	return change.ID
}

func maxVote(change *gerrit.ChangeInfo, label string) int {
	value := 0
	for _, vote := range change.Labels[label].All {
		value = max(value, vote.Value)
	}
	return value
}
