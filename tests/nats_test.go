package tests

import (
	"testing"

	commonnats "github.com/thetroott/troott-common-go/broker/nats"
)

func TestEnvironmentSubjects(t *testing.T) {
	if commonnats.Subjects.UserCreated != "gamrtag.prod.user.created" {
		t.Fatalf("unexpected production subject: %s", commonnats.Subjects.UserCreated)
	}
	if commonnats.DEVSubjects.ComplianceUpdated != "gamrtag.development.compliance.updated" {
		t.Fatalf("unexpected development subject: %s", commonnats.DEVSubjects.ComplianceUpdated)
	}
}
