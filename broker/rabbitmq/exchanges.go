package rabbitmq

type ExchangeSet struct {
	NotifyEmail       string
	NotifySMS         string
	WelcomeEmail      string
	SendOTPEmail      string
	SendOTPSMS        string
	ComplianceUpdated string
	EmailSent         string
	SMSSent           string
	NotifyCreate      string
	NotifyRead        string
}

// exchange catalogs
var Exchanges = ExchangeSet{
	NotifyEmail:       "troott.prod.notify.email",
	NotifySMS:         "troott.prod.notify.sms",
	WelcomeEmail:      "troott.prod.welcome.email",
	SendOTPEmail:      "troott.prod.send.otp.email",
	SendOTPSMS:        "troott.prod.send.otp.sms",
	ComplianceUpdated: "troott.prod.compliance.updated.email",
	EmailSent:         "troott.prod.email.sent",
	SMSSent:           "troott.prod.sms.sent",
	NotifyCreate:      "troott.prod.notify.create",
	NotifyRead:        "troott.prod.notify.read",
}

var STGSExchanges = ExchangeSet{
	NotifyEmail:       "troott.staging.notify.email",
	NotifySMS:         "troott.staging.notify.sms",
	WelcomeEmail:      "troott.staging.welcome.email",
	SendOTPEmail:      "troott.staging.send.otp.email",
	SendOTPSMS:        "troott.staging.send.otp.sms",
	ComplianceUpdated: "troott.staging.compliance.updated.email",
	EmailSent:         "troott.staging.email.sent",
	SMSSent:           "troott.staging.sms.sent",
	NotifyCreate:      "troott.staging.notify.create",
	NotifyRead:        "troott.staging.notify.read",
}

var DEVExchanges = ExchangeSet{
	NotifyEmail:       "troott.dev.notify.email",
	NotifySMS:         "troott.dev.notify.sms",
	WelcomeEmail:      "troott.dev.welcome.email",
	SendOTPEmail:      "troott.dev.send.otp.email",
	SendOTPSMS:        "troott.dev.send.otp.sms",
	ComplianceUpdated: "troott.dev.compliance.updated.email",
	EmailSent:         "troott.dev.email.sent",
	SMSSent:           "troott.dev.sms.sent",
	NotifyCreate:      "troott.dev.notify.create",
	NotifyRead:        "troott.dev.notify.read",
}
