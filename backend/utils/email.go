package utils

import (
	"fmt"
	"log"
	"net/smtp"
	"strconv"
	"strings"
)

// SendOTPEmail sends a 6-digit OTP code to the target email via Gmail SMTP.
// If SMTP credentials are missing, it logs to console for local fallback.
func SendOTPEmail(smtpHost, smtpPortStr, smtpEmail, smtpPassword, toEmail, otp string) error {
	smtpEmail = strings.TrimSpace(smtpEmail)
	smtpPassword = strings.TrimSpace(smtpPassword)

	// Fallback for dev mode when credentials are missing
	if smtpEmail == "" || smtpPassword == "" {
		log.Printf("\n======================================================\n[DEMO MODE] OTP for %s: %s\n(SMTP credentials not found in .env)\n======================================================\n", toEmail, otp)
		return nil
	}

	smtpPort, err := strconv.Atoi(smtpPortStr)
	if err != nil || smtpPort == 0 {
		smtpPort = 587
	}

	addr := fmt.Sprintf("%s:%d", smtpHost, smtpPort)
	auth := smtp.PlainAuth("", smtpEmail, smtpPassword, smtpHost)

	headers := make(map[string]string)
	headers["From"] = fmt.Sprintf("Appointly <%s>", smtpEmail)
	headers["To"] = toEmail
	headers["Subject"] = "Appointly - Your Password Reset OTP"
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	body := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="utf-8">
	<title>Password Reset OTP</title>
</head>
<body style="font-family: 'Segoe UI', Arial, sans-serif; background-color: #f4f6f9; margin: 0; padding: 30px 10px;">
	<div style="max-width: 480px; margin: 0 auto; background: #ffffff; border-radius: 16px; overflow: hidden; box-shadow: 0 10px 30px rgba(0,0,0,0.08); border: 1px solid #e2e8f0;">
		<div style="background: linear-gradient(135deg, #022c73 0%%, #0052cc 100%%); padding: 28px 24px; text-align: center;">
			<h1 style="color: #ffffff; margin: 0; font-size: 24px; font-weight: 800;">Appointly</h1>
			<p style="color: #93c5fd; margin: 6px 0 0 0; font-size: 13px;">Online Appointment Booking System</p>
		</div>
		<div style="padding: 32px 28px;">
			<h2 style="color: #1e293b; margin-top: 0; font-size: 20px; font-weight: 700;">Password Reset Request</h2>
			<p style="color: #475569; font-size: 14px; line-height: 1.6; margin-bottom: 24px;">
				We received a request to reset the password for <strong>%s</strong>. Your 6-digit verification OTP code is:
			</p>
			<div style="background: #f0f7ff; border: 2px dashed #2563eb; border-radius: 12px; padding: 18px; text-align: center; margin-bottom: 24px;">
				<span style="font-size: 32px; font-weight: 800; letter-spacing: 8px; color: #1d4ed8; font-family: monospace;">%s</span>
			</div>
			<p style="color: #64748b; font-size: 13px; line-height: 1.5; margin-bottom: 0;">
				This OTP code is valid for <strong>10 minutes</strong>. If you did not request this, please ignore this email.
			</p>
		</div>
		<div style="background: #f8fafc; border-top: 1px solid #f1f5f9; padding: 16px 24px; text-align: center;">
			<p style="color: #94a3b8; font-size: 12px; margin: 0;">&copy; Appointly System. All rights reserved.</p>
		</div>
	</div>
</body>
</html>`, toEmail, otp)

	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + body

	log.Printf("Attempting to send OTP email to %s via Gmail SMTP (%s)...", toEmail, addr)

	err = smtp.SendMail(addr, auth, smtpEmail, []string{toEmail}, []byte(message))
	if err != nil {
		log.Printf("ERROR: Failed to send OTP email via Gmail SMTP: %v", err)
		return fmt.Errorf("SMTP Delivery Error: %v", err)
	}

	log.Printf("SUCCESS: OTP email sent via Gmail SMTP to %s", toEmail)
	return nil
}

// AppointmentEmailData holds information for sending appointment notification emails.
type AppointmentEmailData struct {
	ToEmail       string
	RecipientName string
	Subject       string
	Title         string
	Message       string
	ServiceTitle  string
	BookingDate   string
	BookingTime   string
	Status        string
	OtherParty    string
}

// SendAppointmentEmail dispatches a formatted HTML notification email for appointments.
func SendAppointmentEmail(smtpHost, smtpPortStr, smtpEmail, smtpPassword string, data AppointmentEmailData) error {
	toEmail := strings.TrimSpace(data.ToEmail)
	if toEmail == "" {
		return nil
	}

	smtpEmail = strings.TrimSpace(smtpEmail)
	smtpPassword = strings.TrimSpace(smtpPassword)

	// Fallback for dev mode when credentials are missing
	if smtpEmail == "" || smtpPassword == "" {
		log.Printf("\n======================================================\n[DEMO MODE] Appointment Email Notification\nTo: %s (%s)\nSubject: %s\nService: %s | Date: %s at %s | Status: %s\nWith: %s\nMessage: %s\n======================================================\n",
			data.RecipientName, toEmail, data.Subject, data.ServiceTitle, data.BookingDate, data.BookingTime, data.Status, data.OtherParty, data.Message)
		return nil
	}

	smtpPort, err := strconv.Atoi(smtpPortStr)
	if err != nil || smtpPort == 0 {
		smtpPort = 587
	}

	addr := fmt.Sprintf("%s:%d", smtpHost, smtpPort)
	auth := smtp.PlainAuth("", smtpEmail, smtpPassword, smtpHost)

	statusColor := "#f59e0b" // Pending - Amber
	switch data.Status {
	case "Confirmed":
		statusColor = "#10b981" // Green
	case "Completed":
		statusColor = "#3b82f6" // Blue
	case "Cancelled":
		statusColor = "#ef4444" // Red
	}

	headers := make(map[string]string)
	headers["From"] = fmt.Sprintf("Appointly <%s>", smtpEmail)
	headers["To"] = toEmail
	headers["Subject"] = data.Subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	body := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="utf-8">
	<title>%s</title>
</head>
<body style="font-family: 'Segoe UI', Arial, sans-serif; background-color: #f4f6f9; margin: 0; padding: 30px 10px;">
	<div style="max-width: 520px; margin: 0 auto; background: #ffffff; border-radius: 16px; overflow: hidden; box-shadow: 0 10px 30px rgba(0,0,0,0.08); border: 1px solid #e2e8f0;">
		<div style="background: linear-gradient(135deg, #022c73 0%%, #0052cc 100%%); padding: 28px 24px; text-align: center;">
			<h1 style="color: #ffffff; margin: 0; font-size: 24px; font-weight: 800;">Appointly</h1>
			<p style="color: #93c5fd; margin: 6px 0 0 0; font-size: 13px;">Online Appointment Booking System</p>
		</div>
		<div style="padding: 32px 28px;">
			<h2 style="color: #1e293b; margin-top: 0; font-size: 20px; font-weight: 700;">%s</h2>
			<p style="color: #475569; font-size: 14px; line-height: 1.6; margin-bottom: 20px;">
				Hello <strong>%s</strong>,<br><br>%s
			</p>

			<div style="background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 12px; padding: 20px; margin-bottom: 24px;">
				<div style="margin-bottom: 12px;">
					<span style="font-size: 11px; font-weight: 700; color: #64748b; text-transform: uppercase; letter-spacing: 0.5px;">Service</span>
					<div style="font-size: 16px; font-weight: 700; color: #0f172a; margin-top: 2px;">%s</div>
				</div>
				<div style="margin-bottom: 12px;">
					<span style="font-size: 11px; font-weight: 700; color: #64748b; text-transform: uppercase; letter-spacing: 0.5px;">Date & Time</span>
					<div style="font-size: 14px; font-weight: 600; color: #1e293b; margin-top: 2px;">%s at %s</div>
				</div>
				<div style="margin-bottom: 12px;">
					<span style="font-size: 11px; font-weight: 700; color: #64748b; text-transform: uppercase; letter-spacing: 0.5px;">With</span>
					<div style="font-size: 14px; font-weight: 600; color: #1e293b; margin-top: 2px;">%s</div>
				</div>
				<div>
					<span style="font-size: 11px; font-weight: 700; color: #64748b; text-transform: uppercase; letter-spacing: 0.5px;">Status</span>
					<div style="margin-top: 4px;">
						<span style="display: inline-block; background-color: %s; color: #ffffff; padding: 4px 12px; border-radius: 20px; font-size: 12px; font-weight: 700;">%s</span>
					</div>
				</div>
			</div>

			<p style="color: #64748b; font-size: 13px; line-height: 1.5; margin-bottom: 0;">
				You can view and manage your appointments anytime from your Appointly dashboard.
			</p>
		</div>
		<div style="background: #f8fafc; border-top: 1px solid #f1f5f9; padding: 16px 24px; text-align: center;">
			<p style="color: #94a3b8; font-size: 12px; margin: 0;">&copy; Appointly System. All rights reserved.</p>
		</div>
	</div>
</body>
</html>`, data.Subject, data.Title, data.RecipientName, data.Message, data.ServiceTitle, data.BookingDate, data.BookingTime, data.OtherParty, statusColor, data.Status)

	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + body

	log.Printf("Attempting to send appointment notification email to %s via SMTP...", toEmail)
	err = smtp.SendMail(addr, auth, smtpEmail, []string{toEmail}, []byte(message))
	if err != nil {
		log.Printf("ERROR: Failed to send appointment email to %s: %v", toEmail, err)
		return err
	}

	log.Printf("SUCCESS: Appointment email sent to %s", toEmail)
	return nil
}

