package tests

import (
	"testing"

	commonnats "github.com/thetroott/troott-common-go/broker/nats"
)

func TestEnvironmentSubjects(t *testing.T) {
	if commonnats.Subjects.UserCreated != "troott.prod.user.created" {
		t.Fatalf("unexpected prod subject: %s", commonnats.Subjects.UserCreated)
	}
	if commonnats.DEVSubjects.ComplianceUpdated != "troott.development.compliance.updated" {
		t.Fatalf("unexpected development subject: %s", commonnats.DEVSubjects.ComplianceUpdated)
	}
}
