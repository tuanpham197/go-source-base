package sendto

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"

	"go.uber.org/zap"
)

const (
	SMTPHost     = "sandbox.smtp.mailtrap.io"
	SMTPPort     = "587" // Mailtrap sử dụng port 587
	SMTPUsername = "084c493d0f9824"
	SMTPPassword = "4c945b673865e2"
)

type EmailAddress struct {
	Address string `json:"address"`
	Name    string `json:"name"`
}

type Mail struct {
	From    EmailAddress
	To      []string
	Subject string
	Body    string
}

func BuildMessage(mail Mail) string {
	msg := "MINE-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\r\n"
	msg += fmt.Sprintf("From: %s\r\n", mail.From.Address)
	msg += fmt.Sprintf("To: %s\r\n", strings.Join(mail.To, ";"))
	msg += fmt.Sprintf("Subject: %s\r\n", mail.Subject)
	msg += fmt.Sprintf("\r\n%s\r\n", mail.Body)

	return msg
}

func SendTextEmail(to []string, from string, otp string) error {
	contentEmail := Mail{
		From: EmailAddress{
			Address: from,
			Name:    "Z-ERP-INTERNAL test",
		},
		To:      to,
		Subject: "OTP Verification",
		Body:    fmt.Sprintf("Your OTP  is %s . Please enter it to verify your account.", otp),
	}

	messageEmail := BuildMessage(contentEmail)

	// send email smtp
	auth := smtp.PlainAuth(
		"",
		global.Config.Mail.Username,
		global.Config.Mail.Password,
		global.Config.Mail.Host,
	)

	err := smtp.SendMail(SMTPHost+":2525", auth, from, to, []byte(messageEmail))

	if err != nil {
		global.Logger.Error("Email send fail", zap.Error(err))
		return err
	}

	return nil
}

func SendTemplateEmail(to []string, from string, nameTemplate string, dataTemplate map[string]interface{}) error {
	htmlBody, err := getTemplate(nameTemplate, dataTemplate)
	if err != nil {
		return err
	}

	return send(to, from, htmlBody)
}

func getTemplate(name string, data map[string]interface{}) (string, error) {
	htmlTemplate := new(bytes.Buffer)

	t := template.Must(template.New(name).ParseFiles("template-email/" + name))
	err := t.Execute(htmlTemplate, data)
	if err != nil {
		return "", err
	}

	return htmlTemplate.String(), nil
}

func send(to []string, from string, htmlTemplate string) error {
	contentEmail := Mail{
		From: EmailAddress{
			Address: from,
			Name:    "Z-ERP-INTERNAL test",
		},
		To:      to,
		Subject: "OTP Verification",
		Body:    htmlTemplate,
	}

	messageEmail := BuildMessage(contentEmail)

	// send email smtp
	auth := smtp.PlainAuth(
		"",
		global.Config.Mail.Username,
		global.Config.Mail.Password,
		global.Config.Mail.Host,
	)

	err := smtp.SendMail(SMTPHost+":2525", auth, from, to, []byte(messageEmail))

	if err != nil {
		global.Logger.Error("Email send fail", zap.Error(err))
		return err
	}

	return nil
}
