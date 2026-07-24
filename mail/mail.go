package mail

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
)

type Mailer struct {
	User string
	Pwd  string
	Host string
	Port string
}

func NewMailer(user, pwd, host, port string) *Mailer {
	return &Mailer{
		User: user,
		Pwd:  pwd,
		Host: host,
		Port: port,
	}
}

type MailerData struct {
	Name  string
	Email string
	Token string
	Url   string
}

type emailConfig struct {
	subject  string
	template string
}

var emailMap = map[string]emailConfig{
	"welcome": {
		subject:  "Welcome to API Manager - Account Activation Required",
		template: welcome_template,
	},
	"activate": {
		subject:  "API Manager - Account Activation Required",
		template: activate_template,
	},
	"pwd_reset": {
		subject:  "Password Reset Request for API Manager",
		template: pwdreset_template,
	},
	"reset_complete": {
		subject:  "Password Changed for API Manager",
		template: completedreset_template,
	},
}

func (m *Mailer) SendEmail(emailType string, data MailerData) error {
	config, ok := emailMap[emailType]
	if !ok {
		return fmt.Errorf("invalid email type provided: %s", emailType)
	}

	tmpl, err := template.New("mail").Parse(baseLayout)
	if err != nil {
		return err
	}
	tmpl, err = tmpl.Parse(config.template)
	if err != nil {
		return err
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return err
	}

	msg := fmt.Sprintf("Subject: %s\nTo: %s\nContent-Type: text/html\n\n%s",
		config.subject, data.Email, body.String())

	auth := smtp.PlainAuth("", m.User, m.Pwd, m.Host)
	return smtp.SendMail(m.Host+":"+m.Port, auth, m.User, []string{data.Email}, []byte(msg))
}