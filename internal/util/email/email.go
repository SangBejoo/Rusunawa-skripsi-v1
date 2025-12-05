package email

import (
	"fmt"
	"net/smtp"
)

// IEmailService defines the interface for email sending services
type IEmailService interface {
	SendEmail(to, subject, body string, isHTML bool) error
	SendVerificationEmail(to, name, verificationToken, baseURL string) error
	SendPasswordResetEmail(to, name, resetToken, baseURL string) error
	SendWelcomeEmail(to, name string) error
}

// Config holds email configuration
type Config struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SenderName   string
	SenderEmail  string
}

// EmailService represents the email sending service using SMTP
type EmailService struct {
	config Config
}

// NewEmailService creates a new email service
func NewEmailService(config Config) *EmailService {
	return &EmailService{
		config: config,
	}
}

// SendEmail sends an email to the specified recipient
func (s *EmailService) SendEmail(to string, subject string, body string, isHTML bool) error {
	// Set email headers
	contentType := "text/plain"
	if isHTML {
		contentType = "text/html"
	}

	// Format the "From" header with the sender name
	from := fmt.Sprintf("%s <%s>", s.config.SenderName, s.config.SenderEmail)

	// Compose the message
	headers := make(map[string]string)
	headers["From"] = from
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = fmt.Sprintf("%s; charset=\"utf-8\"", contentType)

	// Format headers to string
	var message string
	for key, value := range headers {
		message += fmt.Sprintf("%s: %s\r\n", key, value)
	}
	message += "\r\n" + body

	// Simple approach for Gmail: Use smtp.SendMail which handles the STARTTLS correctly
	addr := fmt.Sprintf("%s:%d", s.config.SMTPHost, s.config.SMTPPort)
	auth := smtp.PlainAuth("", s.config.SMTPUsername, s.config.SMTPPassword, s.config.SMTPHost)

	// Send email
	err := smtp.SendMail(addr, auth, s.config.SenderEmail, []string{to}, []byte(message))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// SendVerificationEmail sends a verification email to a new tenant
func (s *EmailService) SendVerificationEmail(to, name, verificationToken string, baseURL string) error {
	// Create HTML content
	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Email Verification</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; }
        .container { padding: 20px; border: 1px solid #ddd; border-radius: 5px; }
        .header { background-color: #4285f4; color: white; padding: 10px; text-align: center; border-radius: 5px 5px 0 0; }
        .content { padding: 20px; }
        .token-box { 
            background-color: #f5f5f5; 
            padding: 15px; 
            border-radius: 5px; 
            text-align: center; 
            font-size: 20px; 
            font-weight: bold;
            margin: 20px 0;
            border: 1px dashed #ccc;
        }
        .footer { text-align: center; margin-top: 20px; font-size: 12px; color: #777; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Verifikasi Email Rusunawa PNJ</h1>
        </div>
        <div class="content">
            <p>Halo %s,</p>
            <p>Terima kasih telah mendaftar sebagai penyewa di Rusunawa PNJ. Untuk melanjutkan proses pendaftaran, silakan gunakan kode verifikasi berikut ini:</p>
            
            <div class="token-box">%s</div>
            
            <p>Masukkan kode verifikasi di atas pada aplikasi Rusunawa PNJ untuk mengaktifkan akun Anda.</p>
            <p>Kode ini akan kedaluwarsa dalam 24 jam.</p>
            <p>Jika Anda tidak melakukan pendaftaran di Rusunawa PNJ, silakan abaikan email ini.</p>
            <p>Terima kasih,<br>Tim Rusunawa PNJ</p>
        </div>
        <div class="footer">
            <p>Email ini dikirim secara otomatis. Mohon tidak membalas email ini.</p>
            <p>&copy; 2025 Rusunawa Politeknik Negeri Jakarta. All rights reserved.</p>
        </div>
    </div>
</body>
</html>`, name, verificationToken)

	// Send the email
	subject := "Verifikasi Email Pendaftaran Rusunawa PNJ"
	return s.SendEmail(to, subject, htmlContent, true)
}

// SendPasswordResetEmail sends a password reset email
func (s *EmailService) SendPasswordResetEmail(to, name, resetToken string, baseURL string) error {
	// Create HTML content
	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Reset Password</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; }
        .container { padding: 20px; border: 1px solid #ddd; border-radius: 5px; }
        .header { background-color: #4285f4; color: white; padding: 10px; text-align: center; border-radius: 5px 5px 0 0; }
        .content { padding: 20px; }
        .token-box { 
            background-color: #f5f5f5; 
            padding: 15px; 
            border-radius: 5px; 
            text-align: center; 
            font-size: 20px; 
            font-weight: bold;
            margin: 20px 0;
            border: 1px dashed #ccc;
        }
        .footer { text-align: center; margin-top: 20px; font-size: 12px; color: #777; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Reset Password Rusunawa PNJ</h1>
        </div>
        <div class="content">
            <p>Halo %s,</p>
            <p>Kami menerima permintaan untuk mengatur ulang password akun Rusunawa PNJ Anda. Silakan gunakan kode reset password berikut:</p>
            
            <div class="token-box">%s</div>
            
            <p>Masukkan kode di atas pada aplikasi Rusunawa PNJ untuk mengatur ulang password Anda.</p>
            <p>Kode ini akan kedaluwarsa dalam 24 jam.</p>
            <p>Jika Anda tidak meminta reset password, silakan abaikan email ini.</p>
            <p>Terima kasih,<br>Tim Rusunawa PNJ</p>
        </div>
        <div class="footer">
            <p>Email ini dikirim secara otomatis. Mohon tidak membalas email ini.</p>
            <p>&copy; 2025 Rusunawa Politeknik Negeri Jakarta. All rights reserved.</p>
        </div>
    </div>
</body>
</html>`, name, resetToken)

	// Send the email
	subject := "Reset Password Akun Rusunawa PNJ"
	return s.SendEmail(to, subject, htmlContent, true)
}

// SendWelcomeEmail sends a welcome email after successful verification
func (s *EmailService) SendWelcomeEmail(to, name string) error {
	subject := "Selamat Datang di Rusunawa PNJ"
	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Welcome to Rusunawa</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; border: 1px solid #ddd; border-radius: 5px; }
        .header { background-color: #4285f4; color: white; padding: 10px; text-align: center; border-radius: 5px 5px 0 0; }
        .content { padding: 20px; }
        .footer { text-align: center; margin-top: 20px; font-size: 12px; color: #777; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Selamat Datang di Rusunawa PNJ</h1>
        </div>
        <div class="content">
            <p>Halo %s,</p>
            <p>Akun Anda telah berhasil diverifikasi! Kami dengan senang hati menyambut Anda di Rusunawa PNJ.</p>
            <p>Anda sekarang dapat mengakses semua fitur aplikasi termasuk:</p>
            <ul>
                <li>Mencari dan memesan unit rumah susun</li>
                <li>Mengelola pembayaran dan tagihan</li>
                <li>Melacak status booking Anda</li>
                <li>Menghubungi dukungan pelanggan kami</li>
            </ul>
            <p>Jika Anda memiliki pertanyaan, jangan ragu untuk menghubungi tim support kami.</p>
            <p>Terima kasih,<br>Tim Rusunawa PNJ</p>
        </div>
        <div class="footer">
            <p>Email ini dikirim secara otomatis. Mohon tidak membalas email ini.</p>
            <p>&copy; 2025 Rusunawa Politeknik Negeri Jakarta. All rights reserved.</p>
        </div>
    </div>
</body>
</html>`, name)
	return s.SendEmail(to, subject, htmlContent, true)
}

// (Removed duplicate and erroneous SendVerificationEmail and SendPasswordResetEmail functions)
