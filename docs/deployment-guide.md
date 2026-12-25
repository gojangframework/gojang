# Deployment Guide

This comprehensive guide covers deploying your Gojang application to production environments including Docker, VPS servers, and cloud platforms.

> 💡 **Looking for distributed deployment and load balancing?** See the [Distributed Deployment Guide](./distributed-deployment.md) for horizontal scaling, load balancing, and high-availability setups.

## Overview

Gojang applications can be deployed to:
- 🐳 **Docker** - Containerized deployments
- 🖥️ **VPS** - Traditional server deployments (DigitalOcean, Linode, etc.)
- ☁️ **Cloud Platforms** - AWS, Google Cloud, Azure, Fly.io
- 🚀 **PaaS** - Heroku, Railway, Render

**What you'll learn:**
- Building production-ready binaries
- Docker containerization
- Environment configuration
- Database setup (SQLite vs PostgreSQL)
- Reverse proxy configuration (Nginx)
- SSL/TLS setup
- Process management
- Monitoring and logging

---

## Pre-Deployment Checklist

Before deploying, ensure:

- [ ] All tests pass: `go test ./...`
- [ ] Code is formatted: `go fmt ./...`
- [ ] No linting errors: `go vet ./...`
- [ ] Environment variables are configured
- [ ] Secrets are not committed to git
- [ ] Database migrations are ready
- [ ] The release binary includes the embedded templates and static assets
- [ ] HTTPS/SSL certificates are obtained
- [ ] Backup strategy is planned
- [ ] Monitoring is set up

For an HTMX 4 rollout, deploy the binary with its embedded views and assets and
refresh tabs opened before the rollout. If you override `CSP_SCRIPT_SRC`, keep
`'self'` so the embedded scripts load. Verify post forms, admin edits, validation,
authentication redirects, and rate limits through the staging HTTPS proxy.
See the [HTMX 4 migration guide](./htmx4-migration.md#verification-and-release).

---

## Building for Production

Use the latest patch of a supported Go release (minimum 1.26.0). Gojang's SQLite and PostgreSQL drivers build with
`CGO_ENABLED=0`, so the web, migration, and seed commands require no C compiler.
The examples below use Bash. In PowerShell, set
`$env:CGO_ENABLED = '0'` before running `go build`.

### Build Optimized Binary

```bash
# Build for Linux (most common server OS)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o gojang-app \
    -ldflags="-s -w" \
    ./app/cmd/web

# Explanation:
# -ldflags="-s -w" removes debug info (smaller binary)
# GOOS=linux for Linux servers
# GOARCH=amd64 for 64-bit processors
```

**Build flags:**
- `-s` - Strip debug information
- `-w` - Omit DWARF symbol table
- Results in ~30-50% smaller binary

### Cross-Platform Builds

```bash
# Build for Linux
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o gojang-linux ./app/cmd/web

# Build for macOS
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o gojang-macos ./app/cmd/web

# Build for Windows
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o gojang-windows.exe ./app/cmd/web

# Build for ARM (Raspberry Pi, etc.)
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o gojang-arm ./app/cmd/web
```

### Using Task for Builds

```bash
# Use the provided Taskfile
task build

# This runs:
# CGO_ENABLED=0 go build -o bin/web ./app/cmd/web
```

---

## Environment Configuration

### PostgreSQL release workflow

Use PostgreSQL with versioned SQL for production deployments. Build all three
binaries from the same tagged checkout using a patched Go toolchain:

```bash
CGO_ENABLED=0 go build -o gojang-web ./app/cmd/web
CGO_ENABLED=0 go build -o gojang-migrate ./app/cmd/migrate
CGO_ENABLED=0 go build -o gojang-permissions ./app/cmd/permissions
```

1. Rehearse the upgrade on a restored copy of the previous release's database.
   Confirm the expected migration history and that records survive. Take a
   fresh backup and verify you can restore it before changing production.
2. Give a single release job the target PostgreSQL URL and permission to
   change the schema. Run `./gojang-migrate up`, review [pending permissions](authorization.md) and run `./gojang-permissions sync`. Once the database is
   initialized, use the same migration history for subsequent releases.
3. When the job succeeds, start the new web instances with
   `AUTO_MIGRATE=false` and the PostgreSQL URL for that same database. Each
   instance checks the schema before serving requests. The web role can use
   separate credentials with permissions for application queries and schema
   inspection.
4. Test a read and a write through the deployed application before completing
   the rollout. Seed the first administrator separately on a fresh install.

A rolling deployment requires both app versions to read and write against the
migrated schema. Add compatible fields in one release, backfill and switch the
application, and remove the old fields in a later release. Verify the startup
schema check for both binaries if old instances may restart mid-rollout.
Stop writes and schedule a maintenance window for changes that break the old
application, such as a direct column rename.

If a migration fails, stop the rollout and inspect the migration history.
Keep the running version when the current schema still supports it. Rehearse
any down migration and verify that it preserves data before using it in
production. For an irreversible change, restore the verified backup with
writes stopped and account for changes made since the backup. See the
[backup steps](#backup-before-migration) and [PostgreSQL walkthrough](postgres-example.md).

### Production Environment Variables

Create `.env` file (never commit to git!):

```bash
# Server
DEVHOST=0.0.0.0
PORT=8080
DEBUG=false
APP_BASE_URL=https://yourdomain.com
ALLOWED_HOSTS=yourdomain.com,www.yourdomain.com

# Database schema managed by the release job
AUTO_MIGRATE=false
DATABASE_URL=postgres://username:password@localhost:5432/gojang?sslmode=require

# Session secret - generate with: openssl rand -base64 32
SESSION_KEY=your-random-32-byte-string-here

# SMTP for emails
SMTP_HOST=smtp.sendgrid.net
SMTP_PORT=587
SMTP_USER=apikey
SMTP_PASS=your-sendgrid-api-key
SMTP_FROM=noreply@yourdomain.com

# Optional: Logging
LOG_LEVEL=info
LOG_FORMAT=json
```

### Generate Secure Secrets

```bash
# Generate SESSION_KEY
openssl rand -base64 32
```

The framework's CSRF middleware uses a cookie and request token. See the
[security summary](./SECURITY-SUMMARY.md#-csrf-protection) for native form and
HTMX handling.

### Environment-Specific Config

```go
// app/gojang/config/config.go
func Load() (*Config, error) {
    cfg := &Config{
        Port:  getEnv("PORT", "8080"),
        Debug: getEnvBool("DEBUG", false),
        
        // Production defaults
        DatabaseURL: getEnv("DATABASE_URL", "postgres://localhost/gojang"),
        SessionKey:  getEnv("SESSION_KEY", ""),
        
        // Security
        AllowedHosts: strings.Split(getEnv("ALLOWED_HOSTS", ""), ","),
    }
    
    // Validate required fields in production
    if !cfg.Debug {
        if cfg.SessionKey == "" {
            return nil, errors.New("SESSION_KEY required in production")
        }
        if cfg.DatabaseURL == "" {
            return nil, errors.New("DATABASE_URL required")
        }
    }
    
    return cfg, nil
}
```

---

## Docker Deployment

### Dockerfile

Create `Dockerfile` in project root:

```dockerfile
# Stage 1: Build
FROM golang:1.26-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the web server and the release migration command
RUN CGO_ENABLED=0 GOOS=linux go build -o gojang-migrate ./app/cmd/migrate
RUN CGO_ENABLED=0 GOOS=linux go build -o gojang-permissions ./app/cmd/permissions
RUN CGO_ENABLED=0 GOOS=linux go build -o gojang-app \
    -ldflags="-s -w" \
    ./app/cmd/web

# Stage 2: Run
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1001 -S gojang && \
    adduser -u 1001 -S gojang -G gojang

# Set working directory
WORKDIR /app

# Copy binaries from builder
COPY --from=builder /app/gojang-app /app/gojang-migrate /app/gojang-permissions ./

# Templates, static assets, i18n files, and migrations are embedded in the binary.

# Change ownership
RUN chown -R gojang:gojang /app

# Switch to non-root user
USER gojang

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider --header='X-Forwarded-Proto: https' http://localhost:8080/ || exit 1

# Run
CMD ["./gojang-app"]
```

**Dockerfile best practices:**
- ✅ Multi-stage build (smaller image)
- ✅ Run as non-root user (security)
- ✅ Health checks (monitoring)
- ✅ Alpine base (minimal size)
- ✅ Static binary (no CGO dependencies)

### Docker Compose

Create `docker-compose.yml`:

```yaml
version: '3.8'

services:
  app:
    build: .
    container_name: gojang-app
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      - PORT=8080
      - DEBUG=false
      - AUTO_MIGRATE=false
      - DATABASE_URL=postgres://gojang:password@db:5432/gojang?sslmode=disable
      - SESSION_KEY=${SESSION_KEY}
    depends_on:
      db:
        condition: service_healthy
    networks:
      - gojang-network
    volumes:
      - ./data:/app/data

  db:
    image: postgres:15-alpine
    container_name: gojang-db
    restart: unless-stopped
    environment:
      - POSTGRES_DB=gojang
      - POSTGRES_USER=gojang
      - POSTGRES_PASSWORD=password
    volumes:
      - postgres-data:/var/lib/postgresql/data
    networks:
      - gojang-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U gojang"]
      interval: 10s
      timeout: 5s
      retries: 5

  nginx:
    image: nginx:alpine
    container_name: gojang-nginx
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf:ro
      - ./ssl:/etc/nginx/ssl:ro
    depends_on:
      - app
    networks:
      - gojang-network

networks:
  gojang-network:
    driver: bridge

volumes:
  postgres-data:
```

### Build and run with Docker Compose

Use the following sequence for the first deployment and each release.
Back up the database and review compatibility before running the migration.

```bash
docker compose build --pull app
docker compose up -d --wait db
docker compose run --rm --no-deps --entrypoint /app/gojang-migrate app up
docker compose run --rm --no-deps --entrypoint /app/gojang-permissions app sync
docker compose up -d app nginx
docker compose logs -f app
```

Run the web startup step after the one-off migration command succeeds.

### .dockerignore

Create `.dockerignore`:

```
# Git
.git
.gitignore

# Development
.env
.env.local
*.log
tmp/
dev.db

# Build artifacts
*.exe
*.dll
*.so
*.dylib
app
web

# Dependencies
vendor/

# IDE
.vscode/
.idea/
*.swp
*.swo

# OS
.DS_Store
Thumbs.db

# Documentation
README.md
docs/

# Tests
*_test.go
```

---

## VPS Deployment

### Server Setup (Ubuntu/Debian)

#### 1. Initial Server Configuration

```bash
# SSH into server
ssh root@your-server-ip

# Update system
apt update && apt upgrade -y

# Create application user
adduser gojang
usermod -aG sudo gojang

# Switch to new user
su - gojang
```

#### 2. Install Dependencies

```bash
# Install required packages
sudo apt install -y nginx postgresql postgresql-contrib certbot python3-certbot-nginx

# Install Go (if building on server)
wget https://go.dev/dl/go1.26.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.26.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Verify Go installation
go version
```

#### 3. Setup PostgreSQL

```bash
# Switch to postgres user
sudo -i -u postgres

# Create database and user
createdb gojang
createuser gojang
psql -c "ALTER USER gojang WITH PASSWORD 'your-secure-password';"
psql -c "GRANT ALL PRIVILEGES ON DATABASE gojang TO gojang;"

# Exit postgres user
exit
```

#### 4. Deploy Application

```bash
# Create application directory
sudo mkdir -p /opt/gojang
sudo chown gojang:gojang /opt/gojang
cd /opt/gojang

# Upload binary (from local machine)
# scp gojang-app gojang-migrate gojang-permissions gojang@your-server-ip:/opt/gojang/

# Or clone a release tag and build on the server
git clone --branch "$RELEASE_TAG" https://github.com/yourusername/your-gojang-app.git .
CGO_ENABLED=0 go build -o gojang-app ./app/cmd/web
CGO_ENABLED=0 go build -o gojang-migrate ./app/cmd/migrate
CGO_ENABLED=0 go build -o gojang-permissions ./app/cmd/permissions

# Create .env file
nano .env
# Add production environment variables
# Save and exit (Ctrl+X, Y, Enter)

# Apply versioned migrations once before starting the web service.
# The web service .env sets AUTO_MIGRATE=false.
./gojang-migrate up
./gojang-permissions sync

# Test run
./gojang-app
# Press Ctrl+C to stop
```

#### 5. Setup Systemd Service

Create `/etc/systemd/system/gojang.service`:

```bash
sudo nano /etc/systemd/system/gojang.service
```

```ini
[Unit]
Description=Gojang Web Application
After=network.target postgresql.service

[Service]
Type=simple
User=gojang
Group=gojang
WorkingDirectory=/opt/gojang
ExecStart=/opt/gojang/gojang-app
Restart=always
RestartSec=5
StandardOutput=append:/var/log/gojang/app.log
StandardError=append:/var/log/gojang/error.log

# Security
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ReadWritePaths=/opt/gojang/data
ProtectHome=true

# Environment
Environment="PORT=8080"
EnvironmentFile=/opt/gojang/.env

[Install]
WantedBy=multi-user.target
```

Start the service:

```bash
# Create log directory
sudo mkdir -p /var/log/gojang
sudo chown gojang:gojang /var/log/gojang

# Reload systemd
sudo systemctl daemon-reload

# Enable service (start on boot)
sudo systemctl enable gojang

# Start service
sudo systemctl start gojang

# Check status
sudo systemctl status gojang

# View logs
sudo journalctl -u gojang -f
```

#### 6. Configure Nginx as Reverse Proxy

Create `/etc/nginx/sites-available/gojang`:

```bash
sudo nano /etc/nginx/sites-available/gojang
```

```nginx
# Rate limiting
limit_req_zone $binary_remote_addr zone=app_limit:10m rate=10r/s;

# Upstream
upstream gojang_backend {
    server 127.0.0.1:8080;
}

# HTTP - redirect to HTTPS
server {
    listen 80;
    listen [::]:80;
    server_name yourdomain.com www.yourdomain.com;
    
    # Let's Encrypt challenge
    location /.well-known/acme-challenge/ {
        root /var/www/html;
    }
    
    # Redirect to HTTPS
    location / {
        return 301 https://$server_name$request_uri;
    }
}

# HTTPS
server {
    listen 443 ssl http2;
    listen [::]:443 ssl http2;
    server_name yourdomain.com www.yourdomain.com;
    
    # SSL certificates (will be set by certbot)
    ssl_certificate /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;
    ssl_trusted_certificate /etc/letsencrypt/live/yourdomain.com/chain.pem;
    
    # SSL configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;
    
    # Security headers
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    
    # Logging
    access_log /var/log/nginx/gojang_access.log;
    error_log /var/log/nginx/gojang_error.log;
    
    # Max upload size
    client_max_body_size 10M;
    
    # Proxy settings
    location / {
        # Rate limiting
        limit_req zone=app_limit burst=20 nodelay;
        
        proxy_pass http://gojang_backend;
        proxy_http_version 1.1;
        
        # Headers
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-Host $host;
        proxy_set_header X-Forwarded-Port $server_port;
        
        # Timeouts
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
        
        # Buffering
        proxy_buffering off;
    }
    
    # Static files are served by the Go app from embedded assets.
}
```

Enable site:

```bash
# Enable site
sudo ln -s /etc/nginx/sites-available/gojang /etc/nginx/sites-enabled/

# Remove default site
sudo rm /etc/nginx/sites-enabled/default

# Test configuration
sudo nginx -t

# Restart Nginx
sudo systemctl restart nginx
```

#### 7. Setup SSL with Let's Encrypt

```bash
# Obtain certificate
sudo certbot --nginx -d yourdomain.com -d www.yourdomain.com

# Follow prompts:
# - Enter email
# - Agree to terms
# - Choose redirect option (2)

# Test renewal
sudo certbot renew --dry-run

# Auto-renewal is set up via cron/systemd timer
```

#### 8. Firewall Setup

```bash
# Enable UFW
sudo ufw enable

# Allow SSH
sudo ufw allow 22/tcp

# Allow HTTP/HTTPS
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp

# Check status
sudo ufw status
```

---

## Cloud Platform Deployments

### Fly.io

**1. Install flyctl:**
```bash
curl -L https://fly.io/install.sh | sh
```

**2. Login:**
```bash
fly auth login
```

**3. Create `fly.toml`:**
```toml
app = "your-app-name"
primary_region = "sjc"

[build]
  dockerfile = "Dockerfile"

[env]
  PORT = "8080"
  DEBUG = "false"

[http_service]
  internal_port = 8080
  force_https = true
  auto_stop_machines = true
  auto_start_machines = true
  min_machines_running = 1

[[vm]]
  cpu_kind = "shared"
  cpus = 1
  memory_mb = 256
```

**4. Deploy:**
```bash
# Create app
fly launch

# Set secrets
fly secrets set SESSION_KEY="your-secret"
fly secrets set DATABASE_URL="your-postgres-url"

# Deploy
fly deploy

# Open in browser
fly open
```

### Railway

**1. Install Railway CLI:**
```bash
npm install -g @railway/cli
```

**2. Login:**
```bash
railway login
```

**3. Initialize:**
```bash
railway init
```

**4. Set environment variables:**
```bash
railway variables set SESSION_KEY="your-secret"
railway variables set DATABASE_URL="your-postgres-url"
```

**5. Deploy:**
```bash
railway up
```

### Heroku

**1. Install Heroku CLI:**
```bash
curl https://cli-assets.heroku.com/install.sh | sh
```

**2. Login:**
```bash
heroku login
```

**3. Create app:**
```bash
heroku create your-app-name
```

**4. Add PostgreSQL:**
```bash
heroku addons:create heroku-postgresql:mini
```

**5. Set environment variables:**
```bash
heroku config:set SESSION_KEY="your-secret"
```

**6. Create `Procfile`:**
```
web: ./gojang-app
```

**7. Deploy:**
```bash
git push heroku main
```

### DigitalOcean App Platform

**1. Create `app.yaml`:**
```yaml
name: gojang-app
services:
- name: web
  github:
    repo: your-username/your-repo
    branch: main
    deploy_on_push: true
  build_command: CGO_ENABLED=0 go build -o gojang-app ./app/cmd/web
  run_command: ./gojang-app
  environment_slug: go
  instance_count: 1
  instance_size_slug: basic-xxs
  http_port: 8080
  envs:
  - key: PORT
    value: "8080"
  - key: DEBUG
    value: "false"
  - key: SESSION_KEY
    type: SECRET
    value: your-secret
  - key: DATABASE_URL
    type: SECRET
    value: ${db.DATABASE_URL}

databases:
- name: db
  engine: PG
  production: true
  version: "15"
```

**2. Deploy via UI or CLI:**
```bash
doctl apps create --spec app.yaml
```

---

## Database Migration Strategies

### Automatic Ent migration

For a new database, the default `AUTO_MIGRATE=true` lets Ent create or update
the schema when the web application starts. This is convenient for development
with `DATABASE_URL=sqlite://./dev.db`.

### Versioned SQL migration

Set `AUTO_MIGRATE=false` when versioned SQL owns the schema. Apply migrations
against the target database once per release before starting the web processes.
The web application checks the schema before serving requests. From the release
source, use `task migrate`. You can also build a standalone migration binary for
a job that has access to the database.

```bash
CGO_ENABLED=0 go build -o gojang-migrate ./app/cmd/migrate
CGO_ENABLED=0 go build -o gojang-permissions ./app/cmd/permissions
./gojang-migrate up
./gojang-permissions sync
```

The command uses the same `DATABASE_URL` as the web application and selects the
embedded SQLite or PostgreSQL migrations. Run seed after the schema is ready.
See the [migration command guide](../app/cmd/migrate/README.md) for connection URLs.

### Backup Before Migration

```bash
# PostgreSQL backup
pg_dump -U gojang gojang > backup.sql

# Restore if needed
psql -U gojang gojang < backup.sql

# SQLite backup using the optional SQLite shell
sqlite3 app.db ".backup backup.db"
```

---

## Monitoring & Logging

### Application Logging

Add structured logging:

```go
import "log/slog"

// Configure logger
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

// Log events
logger.Info("server started", "port", cfg.Port)
logger.Error("database error", "error", err)
```

### System Monitoring

**Check application status:**
```bash
# Service status
sudo systemctl status gojang

# View logs
sudo journalctl -u gojang -f

# View last 100 lines
sudo journalctl -u gojang -n 100
```

**Monitor resources:**
```bash
# CPU and memory usage
htop

# Disk usage
df -h

# Network connections
netstat -tulpn | grep :8080
```

### External Monitoring

**Uptime monitoring:**
- UptimeRobot - https://uptimerobot.com/
- Pingdom - https://www.pingdom.com/
- StatusCake - https://www.statuscake.com/

**Application monitoring:**
- Sentry - Error tracking
- New Relic - Performance monitoring
- DataDog - Full-stack monitoring

---

## Performance Optimization

### Go Application

```go
// Enable HTTP/2
srv := &http.Server{
    Addr:    ":8080",
    Handler: router,
    // Timeouts
    ReadTimeout:  15 * time.Second,
    WriteTimeout: 15 * time.Second,
    IdleTimeout:  60 * time.Second,
    // HTTP/2
    TLSConfig: &tls.Config{
        MinVersion: tls.VersionTLS12,
    },
}
```

### Database Optimization

```go
// Connection pooling
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)

// Use indexes
field.String("email").Unique().Index()

// Eager loading (avoid N+1)
posts, err := client.Post.Query().
    WithAuthor().
    All(ctx)
```

### Nginx Caching

```nginx
# Enable gzip compression
gzip on;
gzip_vary on;
gzip_types text/plain text/css text/xml text/javascript application/javascript application/json;

# Browser caching for static assets
location /static/ {
    expires 1y;
    add_header Cache-Control "public, immutable";
}
```

---

## Security Checklist

Production security essentials:

- [ ] **HTTPS enabled** with valid SSL certificate
- [ ] **Secrets** stored in environment variables (not code)
- [ ] **DEBUG mode** disabled in production
- [ ] **CSRF protection** enabled
- [ ] **Rate limiting** configured (Nginx or middleware)
- [ ] **SQL injection** prevention (use ORM, parameterized queries)
- [ ] **XSS protection** (sanitize input, escape output)
- [ ] **Secure cookies** (HttpOnly, Secure, SameSite)
- [ ] **Password complexity** enforced and passwords hashed with Argon2id
- [ ] **Firewall** configured (allow only 22, 80, 443)
- [ ] **Regular backups** scheduled
- [ ] **Updates** automated (unattended-upgrades)
- [ ] **Monitoring** and alerting set up
- [ ] **Error pages** don't expose sensitive info
- [ ] **Dependencies** regularly updated

---

## Backup Strategy

### Database Backups

**Automated PostgreSQL backups:**

Create `/opt/scripts/backup-db.sh`:

```bash
#!/bin/bash
BACKUP_DIR="/opt/backups"
DATE=$(date +%Y%m%d_%H%M%S)
FILENAME="gojang_backup_$DATE.sql"

# Create backup directory
mkdir -p $BACKUP_DIR

# Dump database
pg_dump -U gojang gojang > $BACKUP_DIR/$FILENAME

# Compress
gzip $BACKUP_DIR/$FILENAME

# Keep only last 7 days
find $BACKUP_DIR -name "gojang_backup_*.sql.gz" -mtime +7 -delete

echo "Backup completed: $FILENAME.gz"
```

**Schedule with cron:**

```bash
# Edit crontab
crontab -e

# Add daily backup at 2 AM
0 2 * * * /opt/scripts/backup-db.sh >> /var/log/backup.log 2>&1
```

**Backup to S3:**

```bash
# Install AWS CLI
sudo apt install awscli

# Configure credentials
aws configure

# Upload to S3
aws s3 cp $BACKUP_DIR/$FILENAME.gz s3://your-bucket/backups/
```

---

## Troubleshooting

### Application Won't Start

```bash
# Check service status
sudo systemctl status gojang

# Check logs
sudo journalctl -u gojang -n 50

# Common issues:
# - Missing .env file
# - Wrong permissions
# - Port already in use
# - Database connection failed
```

### Database Connection Issues

```bash
# Test PostgreSQL connection
psql -U gojang -d gojang -h localhost

# Check PostgreSQL status
sudo systemctl status postgresql

# Check connection string
echo $DATABASE_URL
```

### Nginx Issues

```bash
# Test configuration
sudo nginx -t

# Check Nginx logs
sudo tail -f /var/log/nginx/error.log

# Restart Nginx
sudo systemctl restart nginx
```

### SSL Certificate Issues

```bash
# Test certificate
sudo certbot certificates

# Renew certificate
sudo certbot renew

# Check certificate expiry
echo | openssl s_client -servername yourdomain.com -connect yourdomain.com:443 2>/dev/null | openssl x509 -noout -dates
```

---

## Updating Application

### Zero-Downtime Deployment

**Option 1: Systemd reload**

```bash
# Upload new binary
scp gojang-app gojang@server:/opt/gojang/gojang-app-new

# On server, atomic swap
cd /opt/gojang
mv gojang-app gojang-app-old
mv gojang-app-new gojang-app
chmod +x gojang-app

# Restart service
sudo systemctl restart gojang

# Verify
sudo systemctl status gojang

# If OK, remove old
rm gojang-app-old
```

**Option 2: Blue-Green Deployment**

Run two instances behind load balancer:
1. Deploy to "green" instance
2. Test green instance
3. Switch traffic to green
4. Update "blue" instance

**Option 3: Rolling Update (Docker)**

```bash
# Update docker-compose.yml with new image tag
docker-compose up -d --no-deps --build app

# Docker will gracefully stop old container
# and start new one
```

---

## Scaling

### Vertical Scaling

Upgrade server resources:
- More CPU cores
- More RAM
- Faster disk (SSD)

**Update systemd service limits:**

```ini
[Service]
LimitNOFILE=65536
LimitNPROC=4096
```

### Horizontal Scaling

Run multiple instances behind load balancer:

**Nginx load balancing:**

```nginx
upstream gojang_backend {
    least_conn;  # Load balancing method
    
    server 127.0.0.1:8080;
    server 127.0.0.1:8081;
    server 127.0.0.1:8082;
}
```

**Session management:**

Use persistent session store (Redis):

```go
import "github.com/alexedwards/scs/redisstore"

// Connect to Redis
pool := &redis.Pool{
    Addr: "localhost:6379",
}

// Use Redis for sessions
sessionManager.Store = redisstore.New(pool)
```

> 📚 **For comprehensive distributed deployment guide**, including multi-server architectures, load balancing configurations, health checks, and deployment strategies, see the [Distributed Deployment & Load Balancing Guide](./distributed-deployment.md).

---

## Next Steps

- ✅ **Deploy:** Follow VPS or Docker guide for your setup
- ✅ **Secure:** Complete security checklist
- ✅ **Monitor:** Set up logging and monitoring
- ✅ **Backup:** Schedule automated backups
- ✅ **Test:** Verify all functionality in production
- ✅ **Read:** [Testing Best Practices](./testing-best-practices.md)

---

## Quick Reference

### Useful Commands

```bash
# Build
CGO_ENABLED=0 go build -o gojang-app -ldflags="-s -w" ./app/cmd/web

# Docker
docker build -t gojang-app .
docker run -d -p 8080:8080 gojang-app

# Systemd
sudo systemctl start|stop|restart|status gojang
sudo journalctl -u gojang -f

# Nginx
sudo nginx -t
sudo systemctl reload nginx

# SSL
sudo certbot renew
sudo certbot certificates

# Database
pg_dump -U gojang gojang > backup.sql
psql -U gojang gojang < backup.sql
```

---

Happy deploying! 🚀

### Upgrading the workspace to 0.8

Apply the saved-view migration and permission synchronization before starting
the updated binary. Review the [workspace upgrade guide](admin-workspace.md#upgrade-and-verify)
for permission assignment and rollback. Bulk and import preview tokens are
instance-local. Use sticky routing for a multi-instance deployment or repeat
a preview on the instance serving confirmation.
