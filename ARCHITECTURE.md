# Local SEO — Architecture

## System Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        Cloudflare Edge                          │
│                   localseo.arjism.com (HTTPS)                   │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Cloudflare Tunnel (cf-tunnel)                │
│              http://192.168.88.101:8107 (plain HTTP)            │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                        Nginx Reverse Proxy                      │
│                    :8107 → :8000 (backend)                      │
│                    :8108 → :80 (dashboard)                      │
└────────────────────────────┬────────────────────────────────────┘
                             │
              ┌──────────────┴──────────────┐
              ▼                              ▼
┌──────────────────────┐        ┌──────────────────────┐
│   Python + FastAPI   │        │  React Dashboard     │
│   :8000 (internal)   │        │  :80 (internal)      │
│                      │        │                      │
│  - Google Business   │        │  - Tailwind CSS      │
│  - SEO Audits        │        │  - Audit Reports     │
│  - Competitor Analysis│       │  - Keyword Tracking  │
│  - Scraping          │        │  - Recommendations   │
└──────────┬───────────┘        └──────────────────────┘
           │
           ▼
┌──────────────────────┐
│   Local Storage      │
│   /app/data/         │
└──────────────────────┘
```

## Tech Stack

| Layer | Technology | Version |
|-------|-----------|---------|
| Language | Python | 3.11+ |
| Web Framework | FastAPI | 0.115+ |
| SEO APIs | Google Business Profile | - |
| Web Scraping | BeautifulSoup, Scrapy | - |
| Frontend | React + Vite + TypeScript | Vite 5, React 18 |
| Styling | Tailwind CSS | v3 |
| Deployment | Docker Compose | v3.8 |
| Reverse Proxy | Nginx | - |
| Tunnel | Cloudflare Tunnel | - |

## Key Design Decisions

### 1. Google Business Integration
- Google Business Profile API for local listings
- Review monitoring and response
- Post scheduling and analytics

### 2. SEO Audit Engine
- On-page SEO analysis
- Technical SEO audits
- Competitor benchmarking

### 3. Keyword Tracking
- Local keyword rankings
- Search volume estimates
- SERP feature tracking

### 4. Scraping Infrastructure
- Rate-limited scraping
- Proxy rotation support
- Structured data extraction

## API Endpoints

### Public
| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/health` | Health check |

### Authenticated
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/audit` | Run SEO audit |
| GET | `/api/audits` | List audits |
| POST | `/api/keywords/track` | Track keywords |
| GET | `/api/keywords` | List keywords |
| POST | `/api/competitors` | Analyze competitors |

## Ports

| Service | External | Internal |
|---------|----------|----------|
| Backend | `:8107` | `:8000` |
| Dashboard | `:8108` | `:80` |
