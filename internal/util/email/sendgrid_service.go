package email

import (
	"fmt"
	"os"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

// SendGridEmailService handles email sending via SendGrid
type SendGridEmailService struct {
	apiKey      string
	senderName  string
	senderEmail string
}

// NewSendGridEmailService creates a new SendGrid email service
func NewSendGridEmailService(senderName, senderEmail string) *SendGridEmailService {
	apiKey := os.Getenv("SENDGRID_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("SENDGRID_API") // Fallback for old env var name
	}
	
	return &SendGridEmailService{
		apiKey:      apiKey,
		senderName:  senderName,
		senderEmail: senderEmail,
	}
}

// Verify that SendGridEmailService implements IEmailService
var _ IEmailService = (*SendGridEmailService)(nil)

// SendEmail sends an email via SendGrid
func (s *SendGridEmailService) SendEmail(to, subject, body string, isHTML bool) error {
	if s.apiKey == "" {
		return fmt.Errorf("SENDGRID_API_KEY not configured")
	}

	from := mail.NewEmail(s.senderName, s.senderEmail)
	toEmail := mail.NewEmail("", to)

	// Set content type
	var plainTextContent string
	var htmlContent string

	if isHTML {
		htmlContent = body
		plainTextContent = "Please view this email in HTML format"
	} else {
		plainTextContent = body
		htmlContent = "<p>" + body + "</p>"
	}

	message := mail.NewSingleEmail(from, subject, toEmail, plainTextContent, htmlContent)

	client := sendgrid.NewSendClient(s.apiKey)
	response, err := client.Send(message)
	if err != nil {
		return fmt.Errorf("failed to send email via SendGrid: %w", err)
	}

	// Check if response status indicates success (2xx)
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("SendGrid API error: status code %d, body: %s", response.StatusCode, response.Body)
	}

	fmt.Printf("✅ Email sent successfully via SendGrid\n  To: %s\n  Status: %d\n", to, response.StatusCode)
	return nil
}

// SendVerificationEmail sends a verification email via SendGrid
func (s *SendGridEmailService) SendVerificationEmail(to, name, verificationToken, baseURL string) error {
	subject := "Verifikasi Email Rusunawa PNJ"

	// Create HTML content
	verificationLink := fmt.Sprintf("%s/verify-email?token=%s", baseURL, verificationToken)
	
	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Email Verification</title>
    <style>
        body { 
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; 
            line-height: 1.6; 
            color: #333; 
            max-width: 600px; 
            margin: 0 auto;
            background-color: #f5f5f5;
            padding: 20px;
        }
        .container { 
            background-color: white;
            padding: 40px; 
            border-radius: 8px; 
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .header { 
            background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%);
            color: white; 
            padding: 30px; 
            text-align: center; 
            border-radius: 8px 8px 0 0;
            margin: -40px -40px 30px -40px;
        }
        .header h1 {
            margin: 0;
            font-size: 24px;
        }
        .content { 
            padding: 20px 0;
        }
        .greeting {
            font-size: 16px;
            margin-bottom: 20px;
            color: #555;
        }
        .message {
            margin: 20px 0;
            font-size: 14px;
            color: #666;
            line-height: 1.8;
        }
        .verification-btn {
            display: inline-block;
            background-color: #667eea;
            color: white;
            padding: 12px 30px;
            text-decoration: none;
            border-radius: 5px;
            margin: 20px 0;
            font-weight: bold;
            transition: background-color 0.3s;
        }
        .verification-btn:hover {
            background-color: #764ba2;
        }
        .token-box { 
            background-color: #f9f9f9; 
            padding: 15px; 
            border-radius: 5px; 
            text-align: center; 
            font-size: 13px;
            margin: 20px 0;
            border: 1px solid #e0e0e0;
            word-break: break-all;
            font-family: 'Courier New', monospace;
            color: #333;
        }
        .footer { 
            text-align: center; 
            margin-top: 30px; 
            padding-top: 20px;
            border-top: 1px solid #e0e0e0;
            font-size: 12px; 
            color: #999;
        }
        .footer p {
            margin: 5px 0;
        }
        .warning {
            background-color: #fff3cd;
            border: 1px solid #ffc107;
            color: #856404;
            padding: 10px;
            border-radius: 4px;
            margin: 20px 0;
            font-size: 12px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔐 Verifikasi Email</h1>
            <p style="margin: 10px 0 0 0; opacity: 0.9;">Rusunawa PNJ - Sistem Manajemen Rumah Susun</p>
        </div>
        
        <div class="content">
            <div class="greeting">
                Halo <strong>%s</strong>,
            </div>
            
            <div class="message">
                Terima kasih telah mendaftar di Rusunawa PNJ! Untuk menyelesaikan proses registrasi, silakan verifikasi alamat email Anda dengan mengklik tombol di bawah:
            </div>
            
            <div style="text-align: center;">
                <a href="%s" class="verification-btn">Verifikasi Email Saya</a>
            </div>
            
            <div class="message">
                Atau salin dan tempel link berikut di browser Anda:
            </div>
            
            <div class="token-box">
                %s
            </div>
            
            <div class="warning">
                ⏱️ <strong>Link ini berlaku selama 24 jam.</strong> Jika Anda tidak melakukan pendaftaran, abaikan email ini.
            </div>
            
            <div class="message" style="margin-top: 30px; color: #888; font-size: 13px;">
                Jika Anda mengalami masalah saat mengklik tombol verifikasi, copy dan paste URL di bawah ini ke browser Anda:
                <br>
                <code style="background-color: #f5f5f5; padding: 5px; border-radius: 3px; display: block; margin-top: 10px; overflow-wrap: break-word;">%s</code>
            </div>
        </div>
        
        <div class="footer">
            <p>&copy; 2025 Rusunawa PNJ. Semua hak dilindungi.</p>
            <p>Jangan balas email ini. Untuk bantuan, silakan hubungi support kami.</p>
            <p>
                <a href="https://rusunawa-frontend.vercel.app" style="color: #667eea; text-decoration: none;">Kunjungi Website</a> | 
                <a href="https://rusunawa-frontend.vercel.app/help" style="color: #667eea; text-decoration: none;">Bantuan</a>
            </p>
        </div>
    </div>
</body>
</html>
`, name, verificationLink, verificationToken, verificationLink)

	return s.SendEmail(to, subject, htmlContent, true)
}

// SendWelcomeEmail sends a welcome email after successful verification
func (s *SendGridEmailService) SendWelcomeEmail(to, name string) error {
	subject := "Selamat Datang di Rusunawa PNJ"

	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Welcome</title>
    <style>
        body { 
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; 
            line-height: 1.6; 
            color: #333; 
            max-width: 600px; 
            margin: 0 auto;
            background-color: #f5f5f5;
            padding: 20px;
        }
        .container { 
            background-color: white;
            padding: 40px; 
            border-radius: 8px; 
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .header { 
            background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%);
            color: white; 
            padding: 30px; 
            text-align: center; 
            border-radius: 8px 8px 0 0;
            margin: -40px -40px 30px -40px;
        }
        .header h1 {
            margin: 0;
            font-size: 28px;
        }
        .content { 
            padding: 20px 0;
        }
        .greeting {
            font-size: 16px;
            margin-bottom: 20px;
            color: #555;
        }
        .message {
            margin: 15px 0;
            font-size: 14px;
            color: #666;
            line-height: 1.8;
        }
        .features {
            background-color: #f9f9f9;
            padding: 20px;
            border-radius: 5px;
            margin: 20px 0;
        }
        .feature-item {
            margin: 10px 0;
            padding-left: 20px;
        }
        .feature-item:before {
            content: "✓ ";
            color: #667eea;
            font-weight: bold;
            margin-left: -20px;
        }
        .cta-btn {
            display: inline-block;
            background-color: #667eea;
            color: white;
            padding: 12px 30px;
            text-decoration: none;
            border-radius: 5px;
            margin: 20px 0;
            font-weight: bold;
            transition: background-color 0.3s;
        }
        .cta-btn:hover {
            background-color: #764ba2;
        }
        .footer { 
            text-align: center; 
            margin-top: 30px; 
            padding-top: 20px;
            border-top: 1px solid #e0e0e0;
            font-size: 12px; 
            color: #999;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🎉 Selamat Datang!</h1>
            <p style="margin: 10px 0 0 0; opacity: 0.9;">Rusunawa PNJ</p>
        </div>
        
        <div class="content">
            <div class="greeting">
                Halo <strong>%s</strong>,
            </div>
            
            <div class="message">
                Akun Anda telah berhasil diverifikasi! Kami dengan senang hati menyambut Anda di Rusunawa PNJ.
            </div>
            
            <div class="features">
                <strong>Apa yang bisa Anda lakukan sekarang:</strong>
                <div class="feature-item">Mencari dan memesan unit rumah susun</div>
                <div class="feature-item">Mengelola pembayaran dan tagihan</div>
                <div class="feature-item">Melacak status booking Anda</div>
                <div class="feature-item">Menghubungi dukungan pelanggan kami</div>
            </div>
            
            <div style="text-align: center;">
                <a href="https://rusunawa-frontend.vercel.app/tenant/dashboard" class="cta-btn">Mulai Sekarang</a>
            </div>
            
            <div class="message" style="margin-top: 30px; border-left: 4px solid #667eea; padding-left: 15px; color: #555;">
                <strong>Butuh Bantuan?</strong><br>
                Jika Anda memiliki pertanyaan atau membutuhkan bantuan, tim support kami siap membantu. 
                Hubungi kami melalui email atau aplikasi.
            </div>
        </div>
        
        <div class="footer">
            <p>&copy; 2025 Rusunawa PNJ. Semua hak dilindungi.</p>
            <p>Jangan balas email ini. Untuk bantuan, silakan hubungi support kami.</p>
        </div>
    </div>
</body>
</html>
`, name)

	return s.SendEmail(to, subject, htmlContent, true)
}

// SendPasswordResetEmail sends a password reset email via SendGrid
func (s *SendGridEmailService) SendPasswordResetEmail(to, name, resetToken, baseURL string) error {
	subject := "Atur Ulang Password Rusunawa PNJ"

	resetLink := fmt.Sprintf("%s/reset-password?token=%s", baseURL, resetToken)
	
	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Reset Password</title>
    <style>
        body { 
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; 
            line-height: 1.6; 
            color: #333; 
            max-width: 600px; 
            margin: 0 auto;
            background-color: #f5f5f5;
            padding: 20px;
        }
        .container { 
            background-color: white;
            padding: 40px; 
            border-radius: 8px; 
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .header { 
            background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%);
            color: white; 
            padding: 30px; 
            text-align: center; 
            border-radius: 8px 8px 0 0;
            margin: -40px -40px 30px -40px;
        }
        .header h1 {
            margin: 0;
            font-size: 24px;
        }
        .content { 
            padding: 20px 0;
        }
        .greeting {
            font-size: 16px;
            margin-bottom: 20px;
            color: #555;
        }
        .message {
            margin: 20px 0;
            font-size: 14px;
            color: #666;
            line-height: 1.8;
        }
        .reset-btn {
            display: inline-block;
            background-color: #dc3545;
            color: white;
            padding: 12px 30px;
            text-decoration: none;
            border-radius: 5px;
            margin: 20px 0;
            font-weight: bold;
            transition: background-color 0.3s;
        }
        .reset-btn:hover {
            background-color: #c82333;
        }
        .warning {
            background-color: #fff3cd;
            border: 1px solid #ffc107;
            color: #856404;
            padding: 15px;
            border-radius: 4px;
            margin: 20px 0;
            font-size: 13px;
        }
        .footer { 
            text-align: center; 
            margin-top: 30px; 
            padding-top: 20px;
            border-top: 1px solid #e0e0e0;
            font-size: 12px; 
            color: #999;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔑 Atur Ulang Password</h1>
            <p style="margin: 10px 0 0 0; opacity: 0.9;">Rusunawa PNJ</p>
        </div>
        
        <div class="content">
            <div class="greeting">
                Halo <strong>%s</strong>,
            </div>
            
            <div class="message">
                Kami menerima permintaan untuk mengatur ulang password akun Anda. Klik tombol di bawah untuk membuat password baru:
            </div>
            
            <div style="text-align: center;">
                <a href="%s" class="reset-btn">Atur Ulang Password</a>
            </div>
            
            <div class="message">
                Atau salin dan tempel link berikut di browser Anda:
            </div>
            
            <div style="background-color: #f9f9f9; padding: 15px; border-radius: 5px; text-align: center; margin: 20px 0; border: 1px solid #e0e0e0; word-break: break-all; font-family: 'Courier New', monospace; font-size: 12px; color: #333;">
                %s
            </div>
            
            <div class="warning">
                ⏱️ <strong>Link ini berlaku selama 1 jam.</strong> Jika Anda tidak meminta pengaturan ulang password ini, abaikan email ini atau hubungi support kami segera.
            </div>
            
            <div class="message" style="color: #888; font-size: 13px;">
                Untuk alasan keamanan, kami tidak akan pernah meminta password Anda melalui email. Link di atas hanya berlaku satu kali dan akan kadaluarsa dalam 1 jam.
            </div>
        </div>
        
        <div class="footer">
            <p>&copy; 2025 Rusunawa PNJ. Semua hak dilindungi.</p>
            <p>Jangan balas email ini. Untuk bantuan, silakan hubungi support kami.</p>
        </div>
    </div>
</body>
</html>
`, name, resetLink, resetLink)

	return s.SendEmail(to, subject, htmlContent, true)
}
