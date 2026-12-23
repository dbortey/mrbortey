# Deploying to Hostinger VPS

Target: `mrbortey.switgh.com` on a Hostinger VPS running the Go binary behind nginx.

## 1. Build locally

Frontend assets are built into the binary's public directory, so build them first:

```powershell
npm run build
go build -o app.exe .
```

For a Linux server build from Windows:

```powershell
$env:GOOS = "linux"; $env:GOARCH = "amd64"; go build -o app .
```

## 2. Server setup (first time)

```bash
# on the VPS (Ubuntu example)
sudo apt update && sudo apt install -y nginx
sudo mkdir -p /var/www/mrbortey
```

Upload: the `app` binary, `public/build/` (Vite output), `content/`, `resources/views/` (embedded at build time - not needed), and `.env`.

Note: views and public assets are embedded/served from the binary and `public/`; only `public/build/` and `content/` must sit next to the binary.

```ini
# /etc/systemd/system/mrbortey.service
[Unit]
Description=MrBortey Portfolio
After=network.target

[Service]
WorkingDirectory=/var/www/mrbortey
ExecStart=/var/www/mrbortey/app serve --port 8000
Restart=always
EnvironmentFile=/var/www/mrbortey/.env
User=www-data

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now mrbortey
```

## 3. nginx reverse proxy

```nginx
server {
    listen 80;
    server_name mrbortey.switgh.com;

    location / {
        proxy_pass http://127.0.0.1:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Enable with `sudo ln -s /etc/nginx/sites-available/mrbortey /etc/nginx/sites-enabled/`, then `sudo nginx -t && sudo systemctl reload nginx`, and enable HTTPS (`sudo certbot --nginx -d mrbortey.switgh.com` or Hostinger's SSL tooling pointed at 443).

## 4. Environment

Copy `.env.production.example` to `.env` on the server, fill `APP_KEY`, `MAIL_*` (Gmail app password), and point the DNS A record for `mrbortey.switgh.com` at the VPS IP.

Run migrations after each deploy:

```bash
cd /var/www/mrbortey && ./app migrate
sudo systemctl restart mrbortey
```

## 5. Deploying updates

```powershell
npm run build
$env:GOOS = "linux"; $env:GOARCH = "amd64"; go build -o app .
scp app user@vps:/var/www/mrbortey/app
scp -r public/build user@vps:/var/www/mrbortey/public/
```

Then on the server: `./app migrate && sudo systemctl restart mrbortey`.

## Health check

`https://mrbortey.switgh.com/up` returns 200 when the app is running - point Hostinger's uptime monitor at it.
