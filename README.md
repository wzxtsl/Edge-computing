# Edge-computing (Frontend + Backend Joint Debug Version)

This repository contains two subprojects:

- `ithings-new/`: frontend (Umi + React)
- `CPN/`: backend service (Go + Gin + MongoDB)

This branch/version is configured for **local frontend-backend joint debugging** and has added compatibility APIs for the frontend `iThings` pages.

## Current Status

### What works now

- Frontend and backend can run together locally.
- Frontend API proxy is connected to local backend (`/api -> http://127.0.0.1:8082`).
- Core modules have server-side handlers + MongoDB persistence:
  - Product management
  - Device management
  - Group management
  - Rule management (flow/scene/alarm core flows)
- System management pages required for startup/login and basic user list/role list are supported by compatibility endpoints.

### What is not fully complete yet

- This is **not** a fully production-equivalent backend of original iThings.
- Some advanced APIs/pages still rely on compatibility fallback behavior (especially less-used subdomains), and may not match original business semantics 100%.
- Data model/validation is simplified compared to a strict enterprise backend implementation.

If you need strict one-to-one behavior for every page and endpoint, continue extending backend module-by-module with exact field contracts and business rules.

---

## Requirements

- Node.js >= 14 (tested with newer versions too)
- npm
- Go (1.21+ recommended)
- MongoDB (local)

---

## Quick Start

Open 3 terminals.

### 1) MongoDB

If MongoDB is already running on `27017`, skip this step.

```bash
ss -ltn | grep 27017
```

If no output:

```bash
mkdir -p /tmp/mongo-data
mongod --dbpath /tmp/mongo-data --bind_ip 127.0.0.1 --port 27017
```

### 2) Backend (Go)

```bash
cd ~/Edge-computing/CPN
fuser -k 8082/tcp 2>/dev/null || true
env -u GOROOT go run main.go
```

Expected key log:

- `connect success!!!`
- `Listening and serving HTTP on 0.0.0.0:8082`

### 3) Frontend (Umi)

```bash
cd ~/Edge-computing/ithings-new
npm install --legacy-peer-deps
fuser -k 8000/tcp 2>/dev/null || true
fuser -k 8001/tcp 2>/dev/null || true
rm -rf node_modules/.cache/mfsu node_modules/.cache/.mfsu src/.umi
PORT=8000 npm run start:dev
```

Expected key log:

- `App listening at ...:8000` (or another port if occupied)

---

## Access URL

Use the port printed by frontend startup logs.

Default (if `PORT=8000` succeeded):

- `http://127.0.0.1:8000/#/user/login`

If frontend auto-switches port (for example `8001`), use that port instead.

---

## Common Issues

### 1) `mongod ... Address already in use`

MongoDB is already running on port `27017`. No need to start another instance.

### 2) Frontend starts but page not reachable

- Check the actual listening port in frontend logs.
- Use that port in browser.
- If MFSU cache errors appear, clear cache and restart frontend (commands above).

### 3) Product create returns `500`

If custom `productID` duplicates existing data, backend returns conflict-like error.

By default, frontend can create product without manually entering `productID`; backend auto-generates it.

---

## Notes for GitHub

If publishing this repo, describe it as:

- A local integration/debug version for `ithings-new + CPN`
- Core modules available
- Remaining advanced APIs to be completed progressively

This helps avoid misunderstanding that the backend is a complete official iThings implementation.
