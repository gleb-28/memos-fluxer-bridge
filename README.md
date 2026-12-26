# Memos to Fluxer Bridge 🌉

A lightweight, zero-dependency Go webhook proxy that forwards [Memos](https://github.com/usememos/memos) notifications to a [Fluxer](https://docs.fluxer.com/) channel. 

Designed to be deployed via Docker with minimal resource footprint.

## ✨ Features

- **Zero Dependencies:** Built entirely with the Go standard library.
- **Secure:** Supports Memos' Standard Webhooks HMAC-SHA256 signature verification.
- **Lightweight:** Compiles to a tiny static binary.
- **Docker Ready:** Includes multi-stage Dockerfile and healthchecks.

## ⚙️ Configuration

Create a `.env` file in the root directory (copy from `.env.example`):

```env
# The full Fluxer webhook URL
FLUXER_WEBHOOK_URL=https://fluxer.yourdomain.com/api/v1/webhooks/YOUR_ID/YOUR_TOKEN

# Memos Webhook Signing Secret (Optional but recommended)
MEMOS_SECRET=whsec_YourBase64Secret

# Internal port the Go app listens on INSIDE the container
PORT=8080

# External port exposed on your Host/VPS
HOST_PORT=8080
```

## 🐳 Docker Deployment

Start it up:
```bash
make docker-up
```

## 🔗 Integration Setup

### 1. Fluxer
1. Create a private channel (e.g., `#memos-notification`).
2. Create an Incoming Webhook in that channel.
3. Copy the Webhook URL and paste it into `FLUXER_WEBHOOK_URL` in your `.env`.

### 2. Memos
1. Go to **Settings** → **Webhooks**.
2. Click **Create Webhook**.
3. Set the URL to point to this bridge: `http://your-bridge-ip:8080/` (or `http://memos-bridge:8080/` if using Docker networking).
4. Select the events you want to trigger (e.g., `Memo created`).
5. Save. Copy the generated **Signing Secret** and paste it into `MEMOS_SECRET` in your `.env`.

## 📜 License

MIT

