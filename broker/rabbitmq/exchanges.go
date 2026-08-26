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

var (
	Exchanges     = exchanges("prod")
	STGSExchanges = exchanges("staging")
	DEVExchanges  = exchanges("dev")
)

func exchanges(environment string) ExchangeSet {
	prefix := "gamrtag." + environment + "."
	return ExchangeSet{
		NotifyEmail: prefix + "notify.email", NotifySMS: prefix + "notify.sms",
		WelcomeEmail: prefix + "welcome.email", SendOTPEmail: prefix + "send.otp.email",
		SendOTPSMS: prefix + "send.otp.sms", ComplianceUpdated: prefix + "compliance.updated.email",
		EmailSent: prefix + "email.sent", SMSSent: prefix + "sms.sent",
		NotifyCreate: prefix + "notify.create", NotifyRead: prefix + "notify.read",
	}
}
