package emailutil

import (
	"fmt"
	"net/smtp"
	"os"
)

// SendAdminNotification sends an email to the admin about a new feed submission.
func SendAdminNotification(feedURL string) error {
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	user := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASS")
	from := os.Getenv("SMTP_FROM")
	to := os.Getenv("ADMIN_EMAIL")

	if host == "" || to == "" {
		// SMTP not configured, skip silently or return an error
		return nil
	}

	auth := smtp.PlainAuth("", user, pass, host)

	subject := "Subject: New RSS Feed Submission Pending Approval\r\n"
	body := fmt.Sprintf("A new RSS feed was submitted and is waiting for approval.\r\n\r\nFeed URL: %s\r\n\r\nPlease log in to the Le RSS Admin panel to approve or reject it.\r\n", feedURL)
	msg := []byte(subject + "\r\n" + body)

	addr := host + ":" + port
	err := smtp.SendMail(addr, auth, from, []string{to}, msg)
	return err
}
