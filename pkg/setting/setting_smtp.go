package setting

type SmtpSettings struct {
	Enabled        bool
	Host           string
	User           string
	Password       string
	CertFile       string
	KeyFile        string
	FromAddress    string
	FromName       string
	EhloIdentity   string
	StartTLSPolicy string
	SkipVerify     bool

	SendWelcomeEmailOnSignUp bool
	TemplatesPattern         string

	// ServiceProvider string
}

func (cfg *Cfg) readSmtpSettings() {
	sec := cfg.Raw.Section("smtp")
	cfg.Smtp.Enabled = sec.Key("enabled").MustBool(false)
	cfg.Smtp.Host = sec.Key("host").String()
	cfg.Smtp.User = sec.Key("user").String()
	cfg.Smtp.Password = sec.Key("password").String()
	cfg.Smtp.CertFile = sec.Key("cert_file").String()
	cfg.Smtp.KeyFile = sec.Key("key_file").String()
	cfg.Smtp.FromAddress = sec.Key("from_address").String()
	cfg.Smtp.FromName = sec.Key("from_name").String()
	cfg.Smtp.EhloIdentity = sec.Key("ehlo_identity").String()
	cfg.Smtp.StartTLSPolicy = sec.Key("startTLS_policy").String()
	cfg.Smtp.SkipVerify = sec.Key("skip_verify").MustBool(false)

	emails := cfg.Raw.Section("emails")
	cfg.Smtp.SendWelcomeEmailOnSignUp = emails.Key("welcome_email_on_sign_up").MustBool(false)
	cfg.Smtp.TemplatesPattern = emails.Key("templates_pattern").MustString("emails/*.html")
}

func (cfg *Cfg) ApplySmtpSettings(smtp map[string]interface{}) {
	cfg.Smtp.Enabled = smtp["status"].(bool)
	cfg.Smtp.Host = smtp["hostname"].(string)
	// cfg.Smtp.User = smtp["username"].(string)
	cfg.Smtp.Password = smtp["password"].(string)
	// cfg.Smtp.CertFile = ""
	// cfg.Smtp.KeyFile = ""
	if _, ok := smtp["cert_file"]; ok {
		if smtp["cert_file"] == nil {
			smtp["cert_file"] = ""
		}
		cfg.Smtp.CertFile = smtp["cert_file"].(string)
	}
	if _, ok := smtp["key_file"]; ok {
		if smtp["key_file"] == nil {
			smtp["key_file"] = ""
		}
		cfg.Smtp.KeyFile = smtp["key_file"].(string)
	}
	cfg.Smtp.FromAddress = smtp["email"].(string)
	// if cfg.Smtp.FromName == "" || cfg.Smtp.FromName == "Grafana" {
	cfg.Smtp.FromName = smtp["from_name"].(string)
	// }

	if _, ok := smtp["skip_verify"]; ok {
		if smtp["skip_verify"] == nil {
			smtp["skip_verify"] = false
		}
		cfg.Smtp.SkipVerify = smtp["skip_verify"].(bool)
	}
	if _, ok := smtp["ehlo_identity"]; ok {
		if smtp["ehlo_identity"] == nil {
			smtp["ehlo_identity"] = ""
		}
		cfg.Smtp.EhloIdentity = smtp["ehlo_identity"].(string)
	}
	if _, ok := smtp["start_tls_policy"]; ok {
		if smtp["start_tls_policy"] == nil {
			smtp["start_tls_policy"] = ""
		}
		cfg.Smtp.StartTLSPolicy = smtp["start_tls_policy"].(string)
	}
	if _, ok := smtp["username"]; ok {
		// if smtp["username"] == nil || smtp["username"] == "" {
		// 	smtp["username"] = smtp["email"].(string)
		// }
		cfg.Smtp.User = smtp["username"].(string)
	}
	// if _, ok := smtp["service_provider"]; ok {
	// 	if smtp["service_provider"] == nil {
	// 		smtp["service_provider"] = "Others"
	// 	}
	// 	cfg.Smtp.ServiceProvider = smtp["service_provider"].(string)
	// } else {
	// 	cfg.Smtp.ServiceProvider = "Others"
	// }
}
