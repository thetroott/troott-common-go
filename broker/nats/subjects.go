package nats

type SubjectSet struct {
	UserCreated         string
	UserUpdated         string
	UserDeleted         string
	CountryFound        string
	LocationSaved       string
	NotificationCreated string
	NotificationUpdated string
	NotificationDeleted string
	AuditCreated        string
	AuditUpdated        string
	AuditDeleted        string
	KYCCreated          string
	KYCUpdated          string
	AssetCreated        string
	AssetUpdated        string
	AssetDeleted        string
	BankCreated         string
	BankUpdated         string
	BankDeleted         string
	CoinCreated         string
	CoinUpdated         string
	CoinDeleted         string
	LanguageCreated     string
	LanguageUpdated     string
	LanguageDeleted     string
	ComplianceUpdated   string
}

// subject catalogs
var Subjects = SubjectSet{
	UserCreated:         "troott.prod.user.created",
	UserUpdated:         "troott.prod.user.updated",
	UserDeleted:         "troott.prod.user.deleted",
	CountryFound:        "troott.prod.country.found",
	LocationSaved:       "troott.prod.location.saved",
	NotificationCreated: "troott.prod.notification.created",
	NotificationUpdated: "troott.prod.notification.updated",
	NotificationDeleted: "troott.prod.notification.deleted",
	AuditCreated:        "troott.prod.audit.created",
	AuditUpdated:        "troott.prod.audit.updated",
	AuditDeleted:        "troott.prod.audit.deleted",
	KYCCreated:          "troott.prod.kyc.created",
	KYCUpdated:          "troott.prod.kyc.updated",
	AssetCreated:        "troott.prod.asset.created",
	AssetUpdated:        "troott.prod.asset.updated",
	AssetDeleted:        "troott.prod.asset.deleted",
	BankCreated:         "troott.prod.bank.created",
	BankUpdated:         "troott.prod.bank.updated",
	BankDeleted:         "troott.prod.bank.deleted",
	CoinCreated:         "troott.prod.coin.created",
	CoinUpdated:         "troott.prod.coin.updated",
	CoinDeleted:         "troott.prod.coin.deleted",
	LanguageCreated:     "troott.prod.lang.created",
	LanguageUpdated:     "troott.prod.lang.updated",
	LanguageDeleted:     "troott.prod.lang.deleted",
	ComplianceUpdated:   "troott.prod.compliance.updated",
}

var STGSubjects = SubjectSet{
	UserCreated:         "troott.staging.user.created",
	UserUpdated:         "troott.staging.user.updated",
	UserDeleted:         "troott.staging.user.deleted",
	CountryFound:        "troott.staging.country.found",
	LocationSaved:       "troott.staging.location.saved",
	NotificationCreated: "troott.staging.notification.created",
	NotificationUpdated: "troott.staging.notification.updated",
	NotificationDeleted: "troott.staging.notification.deleted",
	AuditCreated:        "troott.staging.audit.created",
	AuditUpdated:        "troott.staging.audit.updated",
	AuditDeleted:        "troott.staging.audit.deleted",
	KYCCreated:          "troott.staging.kyc.created",
	KYCUpdated:          "troott.staging.kyc.updated",
	AssetCreated:        "troott.staging.asset.created",
	AssetUpdated:        "troott.staging.asset.updated",
	AssetDeleted:        "troott.staging.asset.deleted",
	BankCreated:         "troott.staging.bank.created",
	BankUpdated:         "troott.staging.bank.updated",
	BankDeleted:         "troott.staging.bank.deleted",
	CoinCreated:         "troott.staging.coin.created",
	CoinUpdated:         "troott.staging.coin.updated",
	CoinDeleted:         "troott.staging.coin.deleted",
	LanguageCreated:     "troott.staging.lang.created",
	LanguageUpdated:     "troott.staging.lang.updated",
	LanguageDeleted:     "troott.staging.lang.deleted",
	ComplianceUpdated:   "troott.staging.compliance.updated",
}

var DEVSubjects = SubjectSet{
	UserCreated:         "troott.development.user.created",
	UserUpdated:         "troott.development.user.updated",
	UserDeleted:         "troott.development.user.deleted",
	CountryFound:        "troott.development.country.found",
	LocationSaved:       "troott.development.location.saved",
	NotificationCreated: "troott.development.notification.created",
	NotificationUpdated: "troott.development.notification.updated",
	NotificationDeleted: "troott.development.notification.deleted",
	AuditCreated:        "troott.development.audit.created",
	AuditUpdated:        "troott.development.audit.updated",
	AuditDeleted:        "troott.development.audit.deleted",
	KYCCreated:          "troott.development.kyc.created",
	KYCUpdated:          "troott.development.kyc.updated",
	AssetCreated:        "troott.development.asset.created",
	AssetUpdated:        "troott.development.asset.updated",
	AssetDeleted:        "troott.development.asset.deleted",
	BankCreated:         "troott.development.bank.created",
	BankUpdated:         "troott.development.bank.updated",
	BankDeleted:         "troott.development.bank.deleted",
	CoinCreated:         "troott.development.coin.created",
	CoinUpdated:         "troott.development.coin.updated",
	CoinDeleted:         "troott.development.coin.deleted",
	LanguageCreated:     "troott.development.lang.created",
	LanguageUpdated:     "troott.development.lang.updated",
	LanguageDeleted:     "troott.development.lang.deleted",
	ComplianceUpdated:   "troott.development.compliance.updated",
}
