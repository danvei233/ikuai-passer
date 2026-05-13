# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

ikuaipasser is a port mapping management system for iKuai routers. It automates DNAT port forwarding rules on iKuai routers and integrates with Xiaohei FS (小黑FS) / Lightboat for VPS management. The system has an admin portal and a user-facing portal where end users can create their own accelerate access addresses.

## Build & Run Commands

```bash
# Build
go build -o ./tmp/ikuaipasser.exe ./cmd/server

# Run (dev with hot reload via air)
air

# Run directly
go run ./cmd/server

# Tests
go test ./...
go test ./internal/service/...        # specific package
go test -run TestPortAllocator ./...  # specific test

# Frontend
cd frontend && npm run dev    # dev server
cd frontend && npm run build  # production build (output: frontend/dist/)
```

The server defaults to port 18080. Config is loaded from `config.yaml` (or `IKUAIPASSER_CONFIG` env var). On first run it auto-generates a config with admin/admin credentials.

## Architecture

**Entry point:** `cmd/server/main.go` → `internal/app/app.go` wires everything together.

**Layered structure:**
- `internal/domain/entity/` — GORM models (IKuaiRouter, AccelerateIP, Node, Instance, ServiceRecord, NodeAccelerateIP, PortMapping)
- `internal/httpapi/handler/` — Gin HTTP handlers grouped by domain (admin, auth, port_mapping, access, xiaohei, user_portal)
- `internal/httpapi/dto/` — Request/response DTOs with validator tags
- `internal/httpapi/middleware/` — JWT auth middleware (`RequireAdmin`)
- `internal/service/` — Business logic: PortMappingService, AdminService, AuthService, XiaoheiIntegrationService, XiaoheiUserPortalService, PortAllocator
- `internal/support/` — Shared utilities: AppError, JWT, bcrypt password hashing

**External integrations:**
- `internal/ikuai/` — iKuai router API client (login, CRUD on DNAT rules). Factory pattern caches clients per router. Handles session re-auth automatically.
- `internal/xiaoheiadmin/` — Xiaohei FS admin API (list VPS, goods types, plugin configs)
- `internal/xiaoheiuser/` — Xiaohei FS user API (login, list VPS, port mappings)
- `internal/lightboat/` — Lightboat API (host info, port mappings, port candidates)

**Routing model:** Two router types — `level1` routes to host IP + host-mapped-port; `level2` routes to NAT IP + internal port. Resolved in `resolveTarget()`.

**Port allocation:** `PortAllocator` finds available ports within an AccelerateIP's configured range, avoiding collisions via unique index on `(accelerate_ip_id, protocol, external_port)`.

**Frontend:** Vue 3 + Ant Design Vue + Vite. Built into `frontend/dist/` and served by the Go server as a fallback for unmatched GET routes.

## Key API Structure

- `/api/auth/*` — Admin login (JWT)
- `/api/admin/*` — All admin CRUD, requires `RequireAdmin` middleware
- `/api/access/*` — Public access address lookup by node/instance/service
- `/api/user/*` — User portal (login via Xiaohei, manage own accelerate mappings)

## Database

GORM with auto-migration. Supports SQLite (default), MySQL, PostgreSQL. SQLite has additional partial unique indexes for port slot uniqueness and router rule deduplication.
