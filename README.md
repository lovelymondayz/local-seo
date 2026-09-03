# Local SEO — SEO Audit & Optimization

A comprehensive local SEO platform for auditing websites, tracking keywords, and analyzing competitors.

## Quick Start

```bash
# Clone
git clone https://github.com/lovelymondayz/local-seo.git
cd local-seo

# Start all services
docker compose up -d --build

# Dashboard: http://localhost:8108
# API: http://localhost:8107
```

## Features

- **SEO Audits**: Comprehensive on-page and technical SEO analysis
- **Keyword Tracking**: Monitor local keyword rankings
- **Competitor Analysis**: Benchmark against local competitors
- **Google Business**: Manage and optimize Google Business Profile
- **Actionable Recommendations**: Prioritized SEO improvements
- **White-Label Reports**: Client-ready PDF reports

## API Endpoints

### Public
- `GET /api/health` — Health check

### Authenticated
- `POST /api/audit` — Run SEO audit
- `GET /api/audits` — List audits
- `POST /api/keywords/track` — Track keywords
- `GET /api/keywords` — List keywords
- `POST /api/competitors` — Analyze competitors

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| GOOGLE_BUSINESS_API_KEY | - | Google Business API key |
| API_KEY | - | Tenant API key |
| DATABASE_PATH | /app/data | Data directory |
| OUTPUT_DIR | - | Output directory |
| SCRAPER_RATE_LIMIT | - | Rate limit (req/min) |

## Development

```bash
# Backend only
cd backend
pip install -r requirements.txt
uvicorn src.api:app --reload

# Frontend only
cd frontend
npm install
npm run dev
```

## Deployment

1. Push to `main` → GitHub Action auto-deploys
2. Or manually: `ssh vps && cd /root/local-seo && ./update.sh`

## License

MIT
