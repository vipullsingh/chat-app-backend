package emailconfig

import "chatapp/config/env"

var (
	SMTP_HOST      = "smtp.gmail.com"
	SMTP_PORT      = "587"
	FROM_EMAIL     = "vipu@gmail.com"
	EMAIL_PASSWORD = env.Get("EMAIL_PASSWORD", "")
)
