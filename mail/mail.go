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


func (m *Mailer) SendEmail(emailType string, data MailerData) error {
	
	var subject string
	var contentTmpl string

	switch emailType {
	case "welcome":
		subject = "Welcome to API Manager - Account Activation Required"
		contentTmpl = welcome_template
	case "activate":
		subject = "API Manager - Account Activation Required"
		contentTmpl = activate_template
	case "pwd_reset":
		subject = "Password Reset Request for API Manager"
		contentTmpl = pwdreset_template
	case "reset_complete":
		subject = "Password Changed for API Manager"
		contentTmpl = completedreset_template
	default:
		return fmt.Errorf("invalid email type provided")
	}


	tmpl, err := template.New("mail").Parse(baseLayout)
	if err != nil {
		return err
	}
	tmpl, err = tmpl.Parse(contentTmpl)
	if err != nil {
		return err
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return err
	}

	msg := fmt.Sprintf("Subject: %s\nTo: %s\nContent-Type: text/html\n\n%s",
		subject, data.Email, body.String())

	auth := smtp.PlainAuth("", m.User, m.Pwd, m.Host)
	return smtp.SendMail(m.Host+":"+m.Port, auth, m.User, []string{data.Email}, []byte(msg))
}
