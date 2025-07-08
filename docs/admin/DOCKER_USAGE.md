# 🐳 Docker Commands Quick Reference

## Using the Docker Script (Recommended)

From the project root directory, use these commands:

```powershell
# Start the application
.\scripts\docker.ps1 -Action up -Build

# Start in background/detached mode
.\scripts\docker.ps1 -Action up -Build -Detach

# Stop the application
.\scripts\docker.ps1 -Action down

# Rebuild without cache
.\scripts\docker.ps1 -Action build -NoCache

# View logs
.\scripts\docker.ps1 -Action logs

# Check running services
.\scripts\docker.ps1 -Action ps

# Restart services
.\scripts\docker.ps1 -Action restart
```

## Manual Commands

If you prefer manual commands, **ALWAYS** run from the `deployment` directory:

```powershell
# Change to deployment directory FIRST
cd deployment

# Then run Docker commands
docker compose up --build
docker compose down
docker compose logs -f
```

## Common Mistakes to Avoid

❌ **WRONG:** Running from root directory
```powershell
# This will show environment variable warnings!
docker compose up
```

✅ **CORRECT:** Run from deployment directory or use script
```powershell
cd deployment
docker compose up --build
```

## Environment Variable Issues

If you see warnings like:
```
The "MIDTRANS_SERVER_KEY" variable is not set. Defaulting to a blank string.
```

**This means you're running Docker Compose from the wrong directory!**

### Quick Fix:
1. `cd deployment`
2. `docker compose down`
3. `docker compose up --build`

### Or use the script:
```powershell
.\scripts\docker.ps1 -Action down
.\scripts\docker.ps1 -Action up -Build
```
