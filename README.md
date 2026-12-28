# Memos to Fluxer Bridge 🌉

A lightweight, zero-dependency Go webhook proxy that forwards [Memos](https://github.com/usememos/memos) notifications to a [Fluxer](https://docs.fluxer.com/) channel. 

Designed to be deployed via Docker with minimal resource footprint.

Fully compatible with **Memos v26.11.3+**

## ✨ Features

- **Zero Dependencies:** Built entirely with the Go standard library. No external modules required.
- **Smart Filtering:** Filter by event type, creator username, and memo visibility (Private/Protected/Public).
- **Secure:** Supports Memos' Standard Webhooks HMAC-SHA256 signature verification.
- **Intelligent Linking:** Automatically generates clean, clickable links to memos (and parent memos for comments) using Memos' modern ULID format.
- **Customizable Output:** Choose between full memo content or short snippets.
- **Docker Ready:** Includes a multi-stage Dockerfile and built-in healthchecks.
- **Debug Logging:** Built-in `DEBUG`, `INFO`, and `ERROR` log levels for easy troubleshooting.

##  Installing

```bash
git clone https://github.com/gleb-28/memos-fluxer-bridge.git
```

## ⚙️ Configuration

Create a `.env` file in the root directory (copy from `.env.example`) and set up `FLUXER_WEBHOOK_URL`. All other settings are optional.

## 🔗 Integration Setup

### 1. Fluxer
1. Create a private channel (e.g., `#memos-notification`).
2. Create an Incoming Webhook in that channel.
3. Copy the Webhook URL and paste it into `FLUXER_WEBHOOK_URL` in your `.env`.

### 2. Memos
1. Go to **Settings** → **Webhooks**.
2. Click **Create Webhook**.
3. Set the URL to point to this bridge: `http://your-bridge-ip:8080/` (or `http://memos-bridge:8080/` if using Docker networking).
4. Save. Copy the generated **Signing Secret** and paste it into `MEMOS_SECRET` in your `.env`. 

## 🐳 Docker Deployment

Start it up:
```bash
docker compose up -d --build
```

View logs
```bash
docker compose logs
```

## 🛠️ Troubleshooting

- **Link not showing up?** Ensure MEMOS_BASE_URL is set in your .env without a trailing slash (e.g., https://memos.yourdomain.com, not https://memos.yourdomain.com/).
- **Webhook rejected?** Set LOG_LEVEL=DEBUG in your .env and run docker compose logs. It will print the raw JSON payload and tell you exactly which filter (event, creator, or visibility) is blocking the request.
- **Signature mismatch?** Ensure you copied the entire whsec_... string from Memos into MEMOS_SECRET.
    
## 📜 License

MIT

