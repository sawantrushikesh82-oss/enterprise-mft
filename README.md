# Enterprise Dual-Zone SFTP & Managed File Transfer Platform

Phase 1 MVP foundation for a local Docker Compose environment.

## Services

- `external-sftp`: OpenSSH SFTP endpoint for external partner users.
- `internal-sftp`: OpenSSH SFTP endpoint for internal users and systems.
- `postgres`: PostgreSQL 16 with Phase 1 schema initialization.
- `api`: FastAPI skeleton with health, readiness, configuration, and database wiring.
- `sync-engine`: Go skeleton with config, logging, watcher, rsync, and metrics packages.

## Quick Start

```sh
cp .env.example .env
docker compose up --build
```

API health:

```sh
curl http://localhost:8000/health
```

Expected response:

```json
{"status":"ok","service":"enterprise-mft-api"}
```

## SFTP Access

Default ports:

- External SFTP: `localhost:2222`
- Internal SFTP: `localhost:2223`

Default users:

- External: `partner`
- Internal: `operator`

The checked-in authorized key files contain placeholders. Replace them with real public SSH keys before using SFTP login:

- `services/sftp/external/authorized_keys/partner.pub`
- `services/sftp/internal/authorized_keys/operator.pub`

Each SFTP user is chrooted to `/sftp/users/{username}` and sees:

- `/in`: upload drop zone
- `/out`: download pickup zone

The external SFTP container creates root-owned chroot directories, makes `/in` writable but non-listable for the SFTP group, makes `/out` read-only for that group, and runs `internal-sftp` with a restrictive upload umask so uploaded files in `/in` are not readable by the uploader.
