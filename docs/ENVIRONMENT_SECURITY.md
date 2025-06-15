# 🔐 Environment Variables Security Guide

This document outlines how to securely manage API keys and sensitive configuration in the Rusunawa project.

## 🚨 Security Warning

**NEVER** commit API keys, passwords, or other sensitive information to Git repositories!

## 📋 Quick Setup

1. **Copy the environment template:**
   ```bash
   cp .env.example .env
   ```

2. **Edit `.env` with your actual API keys:**
   ```bash
   # Edit with your preferred editor
   notepad .env      # Windows
   nano .env         # Linux/Mac
   ```

3. **Run the setup script (Windows):**
   ```powershell
   .\scripts\setup-env.ps1
   ```

## 🔑 Required API Keys

### Midtrans Payment Gateway
1. **Sign up** at [Midtrans Dashboard](https://dashboard.midtrans.com/)
2. **Get your keys** from Settings > Access Keys
3. **For Sandbox:**
   - Server Key starts with `SB-Mid-server-`
   - Client Key starts with `SB-Mid-client-`
4. **For Production:**
   - Server Key starts with `Mid-server-`
   - Client Key starts with `Mid-client-`

### Google Gemini AI
1. **Get API key** from [Google AI Studio](https://aistudio.google.com/app/apikey)
2. **Copy the key** to `GEMINI_API_KEY` in your `.env` file

### Gmail SMTP (Optional)
1. **Enable 2-step verification** in your Google account
2. **Generate App Password** at [Google Account Settings](https://myaccount.google.com/apppasswords)
3. **Use the App Password** in `SMTP_PASSWORD` (not your regular password)

## 📁 Environment Files Structure

```
.env                      # Your actual environment variables (NEVER commit)
.env.example             # Template for development (safe to commit)
.env.production.example  # Template for production (safe to commit)
```

## 🛠️ Development vs Production

### Development (.env)
```bash
MIDTRANS_ENVIRONMENT=sandbox
MIDTRANS_SERVER_KEY=SB-Mid-server-xxxxxxxxxx
MIDTRANS_CLIENT_KEY=SB-Mid-client-xxxxxxxxxx
MIDTRANS_DEBUG=true
```

### Production (.env)
```bash
MIDTRANS_ENVIRONMENT=production
MIDTRANS_SERVER_KEY=Mid-server-xxxxxxxxxx
MIDTRANS_CLIENT_KEY=Mid-client-xxxxxxxxxx
MIDTRANS_DEBUG=false
```

## 🔒 Security Best Practices

1. **Never hardcode API keys** in source code
2. **Use environment variables** for all sensitive data
3. **Keep `.env` in `.gitignore`**
4. **Use different API keys** for development and production
5. **Rotate API keys** regularly
6. **Monitor API key usage** in respective dashboards

## 🐳 Docker Deployment

The `docker-compose.yaml` automatically loads environment variables:

```bash
# Start with environment variables
docker-compose --env-file .env up
```

## 🚀 Production Deployment

1. **Copy production template:**
   ```bash
   cp .env.production.example .env
   ```

2. **Fill in production API keys**
3. **Deploy with secure environment variables**

## ⚠️ Troubleshooting

### Common Issues:

1. **"Midtrans API error"** - Check if your keys match the environment (sandbox/production)
2. **"Gemini API failed"** - Verify your API key is valid and has quota remaining
3. **"SMTP authentication failed"** - Use App Password for Gmail, not regular password

### Key Validation:

Run the setup script to validate your configuration:
```powershell
.\scripts\setup-env.ps1
```

## 📞 Support

- **Midtrans:** [Documentation](https://docs.midtrans.com/)
- **Google Gemini:** [AI Studio](https://aistudio.google.com/)
- **Project Issues:** [GitHub Issues](https://github.com/your-repo/issues)

---

**Remember:** Security is everyone's responsibility! 🔐
