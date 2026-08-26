package tests

import (
	"testing"

	"github.com/thetroott/troott-common-go/broker/rabbitmq"
)

func TestEnvironmentExchanges(t *testing.T) {
	if rabbitmq.Exchanges.NotifyEmail != "gamrtag.prod.notify.email" {
		t.Fatalf("unexpected production exchange: %s", rabbitmq.Exchanges.NotifyEmail)
	}
	if rabbitmq.STGSExchanges.NotifySMS != "gamrtag.staging.notify.sms" {
		t.Fatalf("unexpected staging exchange: %s", rabbitmq.STGSExchanges.NotifySMS)
	}
	if rabbitmq.DEVExchanges.WelcomeEmail != "gamrtag.dev.welcome.email" {
		t.Fatalf("unexpected development exchange: %s", rabbitmq.DEVExchanges.WelcomeEmail)
	}
}
