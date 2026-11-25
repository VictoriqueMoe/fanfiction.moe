package email

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
)

type (
	PasswordResetEmailData struct {
		SiteName string
		LinkURL  string
	}

	VerificationEmailData struct {
		SiteName string
		LinkURL  string
		Change   bool
	}

	EmailChangedEmailData struct {
		SiteName string
		NewEmail string
		LinkURL  string
	}

	NotificationEmailData struct {
		Subject   string
		ActorName string
		Action    string
		Title     string
		Quote     []string
		LinkURL   string
		SiteName  string
	}

	TestEmailData struct {
		SiteName string
	}
)

var (
	//go:embed templates/*.tmpl
	templateFS embed.FS

	tmpl = template.Must(template.ParseFS(templateFS, "templates/*.tmpl"))
)

func render(name, subject string, data any) (string, string, error) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return "", "", fmt.Errorf("render %s: %w", name, err)
	}

	return subject, buf.String(), nil
}

func PasswordResetEmail(siteName, linkURL string) (subject string, body string, err error) {
	subject = fmt.Sprintf("Reset your %s password", siteName)

	data := PasswordResetEmailData{
		SiteName: siteName,
		LinkURL:  linkURL,
	}

	return render("password_reset.tmpl", subject, data)
}

func EmailChangedEmail(siteName, newEmail, linkURL string) (subject string, body string, err error) {
	subject = fmt.Sprintf("A new email address was requested for your %s account", siteName)

	data := EmailChangedEmailData{
		SiteName: siteName,
		NewEmail: newEmail,
		LinkURL:  linkURL,
	}

	return render("email_changed.tmpl", subject, data)
}

func NotificationEmail(data NotificationEmailData) (subject string, body string, err error) {
	data.Subject = fmt.Sprintf("%s %s", data.ActorName, data.Action)

	return render("notification.tmpl", data.Subject, data)
}

func TestEmail(siteName string) (subject string, body string, err error) {
	subject = "Test email from " + siteName

	return render("test_email.tmpl", subject, TestEmailData{SiteName: siteName})
}

func VerificationEmail(data VerificationEmailData) (subject string, body string, err error) {
	subject = fmt.Sprintf("Confirm your %s email address", data.SiteName)
	if data.Change {
		subject = fmt.Sprintf("Confirm your new %s email address", data.SiteName)
	}

	return render("verify_email.tmpl", subject, data)
}
