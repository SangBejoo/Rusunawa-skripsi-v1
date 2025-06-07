package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/SangBejoo/Rusunawa/internal/util/email"
)

func main() {
	// Parse command-line flags for email configuration
	smtpHost := flag.String("smtp-host", os.Getenv("SMTP_HOST"), "SMTP server host")
	smtpPortStr := os.Getenv("SMTP_PORT")
	smtpPort := flag.Int("smtp-port", 587, "SMTP server port")
	if smtpPortStr != "" {
		var port int
		fmt.Sscanf(smtpPortStr, "%d", &port)
		*smtpPort = port
	}

	smtpUser := flag.String("smtp-user", os.Getenv("SMTP_USERNAME"), "SMTP username")
	smtpPass := flag.String("smtp-pass", os.Getenv("SMTP_PASSWORD"), "SMTP password")
	senderName := flag.String("sender-name", os.Getenv("EMAIL_SENDER_NAME"), "Sender name")
	senderEmail := flag.String("sender-email", os.Getenv("EMAIL_SENDER_ADDRESS"), "Sender email")
	recipientEmail := flag.String("to", "", "Recipient email address")
	testType := flag.String("type", "verification", "Test type: verification, reset, or both")
	flag.Parse()
	// Check required parameters
	if *smtpHost == "" {
		*smtpHost = "smtp.gmail.com"
	}
	if *smtpUser == "" {
		*smtpUser = "rusunawapnj@gmail.com"
	}
	if *smtpPass == "" {
		*smtpPass = "dlxf ccpv exna yoce" // App Password for Gmail
	}
	if *senderName == "" {
		*senderName = "Rusunawa PNJ"
	}
	if *senderEmail == "" {
		*senderEmail = "rusunawapnj@gmail.com"
	}

	if *recipientEmail == "" {
		if len(flag.Args()) > 0 {
			*recipientEmail = flag.Args()[0]
		} else {
			fmt.Println("Please provide a recipient email with the -to flag or as the last argument")
			flag.PrintDefaults()
			os.Exit(1)
		}
	}

	// Create email configuration
	config := email.Config{
		SMTPHost:     *smtpHost,
		SMTPPort:     *smtpPort,
		SMTPUsername: *smtpUser,
		SMTPPassword: *smtpPass,
		SenderName:   *senderName,
		SenderEmail:  *senderEmail,
	}

	// Create email service
	emailService := email.NewEmailService(config)

	// Print configuration for debugging
	fmt.Printf("Using SMTP configuration:\n")
	fmt.Printf("  Host: %s\n", config.SMTPHost)
	fmt.Printf("  Port: %d\n", config.SMTPPort)
	fmt.Printf("  Username: %s\n", config.SMTPUsername)
	fmt.Printf("  Password: %s\n", "********") // Don't print the actual password
	fmt.Printf("  Sender: %s <%s>\n", config.SenderName, config.SenderEmail)
	fmt.Printf("  Recipient: %s\n", *recipientEmail)

	baseURL := os.Getenv("APP_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8001"
	}

	var err error
	if *testType == "verification" || *testType == "both" {
		// Send a test verification email
		fmt.Println("Sending verification email...")
		err = emailService.SendVerificationEmail(
			*recipientEmail,
			"Test User",
			"test-verification-token-123",
			baseURL,
		)
		if err != nil {
			log.Fatalf("Error sending verification email: %v", err)
		}
		fmt.Printf("Test verification email sent to %s\n", *recipientEmail)
	}

	if *testType == "reset" || *testType == "both" {
		// Send a test password reset email
		fmt.Println("Sending password reset email...")
		err = emailService.SendPasswordResetEmail(
			*recipientEmail,
			"Test User",
			"test-reset-token-456",
			baseURL,
		)
		if err != nil {
			log.Fatalf("Error sending password reset email: %v", err)
		}
		fmt.Printf("Test password reset email sent to %s\n", *recipientEmail)
	}
}
