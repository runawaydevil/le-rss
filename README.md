# Le RSS

A minimalist, high-density, server-side rendered (SSR) feed aggregator written in Go. No bloated reactive JavaScript — just pure backend resilience.

## Features

- **SSR-First Architecture**: Built on top of SQLite with hard constraints on data persistence.
- **Dockerized**: Fully encapsulated to run via Docker on any machine or VPS.
- **Admin Workflow**: Anyone can submit feeds, but they require admin approval.
- **Email Notifications**: Native SMTP notifications for pending approvals.

## Quick Start (Docker)

1. Copy the environment config:
   ```bash
   cp .env.example .env
   ```
2. Configure your `ADMIN_USER`, `ADMIN_PASS`, and SMTP credentials in `.env`.
3. Boot the system:
   ```bash
   docker compose up -d --build
   ```

The app will run on `http://localhost:8080`.
Admin panel is securely located at `http://localhost:8080/admin`.

## Database Management

To clear out obsolete containers while preserving your database:
```bash
docker compose down
```

**WARNING**: To wipe everything (including your database), explicitly remove volumes:
```bash
docker compose down -v
```

---

**Developed by Pablo Murad**
- Email: pablomurad@pm.me
- Version: v.0.0.1
