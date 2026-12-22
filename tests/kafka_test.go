package tests

import (
	"testing"

	"github.com/thetroott/troott-common-go/broker/kafka"
)

func TestKafkaTopicCatalogs(t *testing.T) {
	if kafka.Topics.EventIngested != "troott.prod.event.ingested" {
		t.Fatalf("prod topic: %q", kafka.Topics.EventIngested)
	}
	if kafka.STGTopics.InvoicePaid != "troott.staging.invoice.paid" {
		t.Fatalf("staging topic: %q", kafka.STGTopics.InvoicePaid)
	}
	if kafka.DEVTopics.PaymentSucceeded != "troott.dev.payment.succeeded" {
		t.Fatalf("dev topic: %q", kafka.DEVTopics.PaymentSucceeded)
	}
}
