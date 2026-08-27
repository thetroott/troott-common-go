package tests

import (
	"testing"

	"github.com/thetroott/troott-common-go/broker/rabbitmq"
)

func TestEnvironmentExchanges(t *testing.T) {
	if rabbitmq.Exchanges.NotifyEmail != "troott.prod.notify.email" {
		t.Fatalf("unexpected prod exchange: %s", rabbitmq.Exchanges.NotifyEmail)
	}
	if rabbitmq.STGSExchanges.NotifySMS != "troott.staging.notify.sms" {
		t.Fatalf("unexpected staging exchange: %s", rabbitmq.STGSExchanges.NotifySMS)
	}
	if rabbitmq.DEVExchanges.WelcomeEmail != "troott.dev.welcome.email" {
		t.Fatalf("unexpected dev exchange: %s", rabbitmq.DEVExchanges.WelcomeEmail)
	}
}
