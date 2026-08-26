package types

import "time"

type SyncAction string
type SyncType string
type SyncNotify string
type DateCompare string
type SentcompPattern string
type SentcompLikely string
type FormatDateType string

const (
	DateEqual        DateCompare = "equal"
	DateGreaterThan  DateCompare = "greaterthan"
	DateLessThan     DateCompare = "lessthan"
	DateGreaterEqual DateCompare = "greaterequal"
	DateLessEqual    DateCompare = "lessequal"

	SentcompInOrder SentcompPattern = "in-order"
	SentcompRandom  SentcompPattern = "random"

	FormatBasic             FormatDateType = "basic"
	FormatDateTime          FormatDateType = "datetime"
	FormatDateTimeSlash     FormatDateType = "datetime-slash"
	FormatDateTimeSeparated FormatDateType = "datetime-separated"
	FormatSeparated         FormatDateType = "separated"
	FormatLocalTime         FormatDateType = "localtime"
	FormatSlashed           FormatDateType = "slashed"

	SyncUserUpdated         SyncAction = "user.updated"
	SyncUserDeleted         SyncAction = "user.deleted"
	SyncUserCreated         SyncAction = "user.created"
	SyncCountryFound        SyncAction = "country.found"
	SyncUserAPIKey          SyncAction = "user.apikey"
	SyncActionUpdated       SyncAction = "action.update"
	SyncActionCreated       SyncAction = "action.create"
	SyncActionDeleted       SyncAction = "action.delete"
	SyncAuditCreated        SyncAction = "audit.created"
	SyncAuditUpdated        SyncAction = "audit.updated"
	SyncAuditDeleted        SyncAction = "audit.deleted"
	SyncNotificationCreated SyncAction = "notification.created"
	SyncNotificationUpdated SyncAction = "notification.updated"
	SyncNotificationDeleted SyncAction = "notification.deleted"
	SyncKYCUpdated          SyncAction = "kyc.updated"
	SyncKYBUpdated          SyncAction = "kyb.updated"

	SyncTypeCompliance      SyncType = "type.compliance"
	SyncTypeRegister        SyncType = "type.register"
	SyncTypeLogin           SyncType = "type.login"
	SyncTypeUpdate          SyncType = "type.update"
	SyncTypeDelete          SyncType = "typ.delete"
	SyncTypeCreate          SyncType = "type.create"
	SyncTypeAudit           SyncType = "type.audit"
	SyncTypeNotify          SyncType = "type.noitfy"
	SyncTypePasswordChanged SyncType = "type.password.changed"
	SyncTypeForgotPassword  SyncType = "type.forgot.password"
	SyncTypeInviteUser      SyncType = "type.invite.user"

	SyncNotifySMSOTP          SyncNotify = "notify.sms.otp"
	SyncNotifyEmailOTP        SyncNotify = "notify.email.otp"
	SyncNotifyWelcomeEmail    SyncNotify = "notify.welcome.email"
	SyncNotifyEmailLink       SyncNotify = "notify.email.link"
	SyncNotifyCompliance      SyncNotify = "notify.compliance"
	SyncNotifyPasswordChanged SyncNotify = "notify.password.changed"
	SyncNotifyForgotPassword  SyncNotify = "notify.forgot.password"
	SyncNotifyInviteUser      SyncNotify = "notify.invite.user"
	SyncNotifyCreate          SyncNotify = "notify.create"
	SyncNotifyRead            SyncNotify = "notify.read"
	SyncNotifyDelete          SyncNotify = "notify.delete"
)

type DateToday struct {
	Year      int       `json:"year"`
	Month     int       `json:"month"`
	MonthName string    `json:"monthName"`
	Date      int       `json:"date"`
	Week      int       `json:"week"`
	Day       int       `json:"day"`
	DayName   string    `json:"dayName"`
	Hour      int       `json:"hour"`
	Min       int       `json:"min"`
	Sec       int       `json:"sec"`
	Milli     int       `json:"milli"`
	ISO       string    `json:"ISO"`
	Dayjs     time.Time `json:"dayjs"`
	DateTime  int64     `json:"dateTime"`
}

type MonthsSplit struct {
	Start int   `json:"start"`
	End   int   `json:"end"`
	Dates []int `json:"dates"`
}

type DatesSplit struct {
	Label string   `json:"label"`
	Start string   `json:"start"`
	End   string   `json:"end"`
	Dates []string `json:"dates"`
}

type StringToBase64DTO struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

type Base64ToStringDTO = StringToBase64DTO

type ArrayToObjectDTO struct {
	Type  string `json:"type"`
	Key   string `json:"key"`
	Value any    `json:"value"`
}

type SlugitOptions struct {
	Lowercase *bool  `json:"lowercase,omitempty"`
	Separator string `json:"separator,omitempty"`
}

type SlugitDTO struct {
	Data    string        `json:"data"`
	Options SlugitOptions `json:"options,omitempty"`
}

type DateIsPastDTO struct {
	CurrentDate string `json:"currentDate"`
	CompareDate string `json:"compareDate"`
}

type VerifyJWTDTO struct {
	Token    string `json:"token"`
	Secret   string `json:"secret"`
	IsAPIKey bool   `json:"isApiKey"`
}

type VerifyJWTResult struct {
	Error bool `json:"error"`
	Data  any  `json:"data"`
}

type RedisConnOptions struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	User     string `json:"user"`
	TLS      bool   `json:"tls"`
}

type RedisData struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

type UserPermission struct {
	Group   string   `json:"group"`
	Actions []string `json:"actions"`
}

type PermitOptions struct {
	Group           string           `json:"group"`
	Actions         []string         `json:"actions"`
	Roles           []string         `json:"roles"`
	UserType        string           `json:"userType"`
	UserPermissions []UserPermission `json:"userPermissions"`
}

type SentCompDTO struct {
	Text1   string          `json:"text1"`
	Text2   string          `json:"text2"`
	Pattern SentcompPattern `json:"pattern"`
}

type SentCompResultDTO struct {
	Score   float64        `json:"score"`
	Likely  SentcompLikely `json:"likely"`
	Message string         `json:"message"`
}

type DayName struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type DateRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Diff  float64   `json:"diff"`
}

type MonthBoundary struct {
	Date      time.Time `json:"date"`
	Converted DateToday `json:"converted"`
}

type ISOFormat struct {
	Date string `json:"date"`
	Time string `json:"time"`
}

type ObjectEntry struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
	Type  string `json:"type"`
}
