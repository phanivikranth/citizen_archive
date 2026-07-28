package config

const (
	D1Binding      = "DB"
	R2Binding      = "PHOTOS"
	KVBinding      = "SESSIONS"
	SessionCookie  = "ca_session"
	SessionTTLSecs = 7 * 24 * 60 * 60
	SessionKVPrefix = "session:"
)

type Config struct {
	AppBaseURL              string
	AuthBaseURL             string
	StreamAccountID         string
	StreamAPIToken          string
	StreamWebhookSecret     string
	StreamCustomerSubdomain string
}

func FromEnv(getenv func(string) string) Config {
	return Config{
		AppBaseURL:              getenv("APP_BASE_URL"),
		AuthBaseURL:             getenv("AUTH_BASE_URL"),
		StreamAccountID:         getenv("STREAM_ACCOUNT_ID"),
		StreamAPIToken:          getenv("STREAM_API_TOKEN"),
		StreamWebhookSecret:     getenv("STREAM_WEBHOOK_SECRET"),
		StreamCustomerSubdomain: getenv("STREAM_CUSTOMER_SUBDOMAIN"),
	}
}
