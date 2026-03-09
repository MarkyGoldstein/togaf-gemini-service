# TOGAF Gemini Service

HTTP service that generates TOGAF enterprise architecture analyses using Google Gemini API.

## Endpoints

- `GET /health` - Health check
- `POST /togafanalyze` - Generate TOGAF analysis

## Input

```json
{
  "company_name": "PackSys Global AG",
  "industry": "Manufacturing / Industrial Machinery",
  "website": "https://www.packsysglobal.com"
}
```

| Field | Required | Description |
|-------|----------|-------------|
| `company_name` | Yes | Name of the company |
| `industry` | Yes | Industry sector |
| `website` | No | Company website URL |

## Output

```json
{
  "analysis": "# TOGAF Analysis - ...\n\n## Company Overview\n..."
}
```

## Environment Variables / Secrets

- `GEMINI_API_KEY` - Google Gemini API key (stored in Secret Manager)
- `PORT` - Server port (default: 8080)

## Quick Start

### Local Development

```bash
export GEMINI_API_KEY=your_api_key
go run main.go
```

Test:
```bash
curl -X POST http://localhost:8080/togafanalyze \
  -H "Content-Type: application/json" \
  -d '{"company_name": "PackSys Global AG", "industry": "Manufacturing", "website": "https://www.packsysglobal.com"}'
```

### Docker

```bash
docker build -t togaf-gemini-service .
docker run -p 8080:8080 -e GEMINI_API_KEY=your_api_key togaf-gemini-service
```

## Deployment

### Prerequisites

1. Store Gemini API key in Secret Manager:
```bash
echo -n "your_gemini_api_key" | gcloud secrets create GEMINI_API_KEY --data-file=- \
  --project=crm-incoming-data-and-enrich
```

2. Grant Cloud Build access to secrets:
```bash
gcloud projects add-iam-policy-binding crm-incoming-data-and-enrich \
  --member="serviceAccount:crm-incoming-data-and-enrich@cloudbuild.gserviceaccount.com" \
  --role="roles/secretmanager.secretAccessor"
```

### Option 1: Cloud Build (Recommended)

Push to master and Cloud Build will trigger automatically:
```bash
git push origin master
```

Or manually:
```bash
gcloud builds submit . --config=cloudbuild.yaml
```

### Option 2: Manual gcloud

```bash
PROJECT_ID="crm-incoming-data-and-enrich"
REGION="europe-west6"

# Build and push image
gcloud builds submit --project=$PROJECT_ID --config=cloudbuild.yaml

# Deploy
gcloud run deploy togaf-gemini-service \
  --image=gcr.io/$PROJECT_ID/togaf-gemini-service:latest \
  --platform=managed \
  --region=$REGION \
  --allow-unauthenticated \
  --set-secrets=GEMINI_API_KEY=projects/$PROJECT_ID/secrets/GEMINI_API_KEY/versions:latest
```

## Files

```
├── main.go              # Go HTTP service
├── Dockerfile          # Container build
├── cloudbuild.yaml    # Cloud Build config (uses Secret Manager)
├── deploy.sh          # Deployment script
├── terraform/         # Terraform config
│   └── main.tf
└── README.md
```

## GCP Project

- Project: `crm-incoming-data-and-enrich`
- Region: `europe-west6` (Zurich)
- Secret: `GEMINI_API_KEY` (in Secret Manager)
