package nats

type SubjectSet struct {
	UserCreated, UserUpdated, UserDeleted                         string
	CountryFound, LocationSaved                                   string
	NotificationCreated, NotificationUpdated, NotificationDeleted string
	AuditCreated, AuditUpdated, AuditDeleted                      string
	KYCCreated, KYCUpdated                                        string
	AssetCreated, AssetUpdated, AssetDeleted                      string
	BankCreated, BankUpdated, BankDeleted                         string
	CoinCreated, CoinUpdated, CoinDeleted                         string
	LanguageCreated, LanguageUpdated, LanguageDeleted             string
	ComplianceUpdated                                             string
}

var (
	Subjects    = subjects("prod")
	STGSubjects = subjects("staging")
	DEVSubjects = subjects("development")
)

func subjects(environment string) SubjectSet {
	prefix := "gamrtag." + environment + "."
	return SubjectSet{
		UserCreated: prefix + "user.created", UserUpdated: prefix + "user.updated", UserDeleted: prefix + "user.deleted",
		CountryFound: prefix + "country.found", LocationSaved: prefix + "location.saved",
		NotificationCreated: prefix + "notification.created", NotificationUpdated: prefix + "notification.updated", NotificationDeleted: prefix + "notification.deleted",
		AuditCreated: prefix + "audit.created", AuditUpdated: prefix + "audit.updated", AuditDeleted: prefix + "audit.deleted",
		KYCCreated: prefix + "kyc.created", KYCUpdated: prefix + "kyc.updated",
		AssetCreated: prefix + "asset.created", AssetUpdated: prefix + "asset.updated", AssetDeleted: prefix + "asset.deleted",
		BankCreated: prefix + "bank.created", BankUpdated: prefix + "bank.updated", BankDeleted: prefix + "bank.deleted",
		CoinCreated: prefix + "coin.created", CoinUpdated: prefix + "coin.updated", CoinDeleted: prefix + "coin.deleted",
		LanguageCreated: prefix + "lang.created", LanguageUpdated: prefix + "lang.updated", LanguageDeleted: prefix + "lang.deleted",
		ComplianceUpdated: prefix + "compliance.updated",
	}
}
