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

## Environment Variables

- `GEMINI_API_KEY` - Google Gemini API key (required)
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

### Option 1: Cloud Build (Recommended)

```bash
# Set your API key
export GEMINI_API_KEY=your_gemini_api_key

# Deploy
./deploy.sh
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
  --set-env-vars GEMINI_API_KEY=your_api_key
```

### Option 3: Terraform

```bash
cd terraform
terraform init
terraform apply \
  -var="project_id=$PROJECT_ID" \
  -var="gemini_api_key=$GEMINI_API_KEY"
```

## Files

```
├── main.go              # Go HTTP service
├── Dockerfile          # Container build
├── cloudbuild.yaml     # Cloud Build config
├── deploy.sh          # Deployment script
├── terraform/         # Terraform config
│   └── main.tf
└── README.md
```

## GCP Project

- Project: `crm-incoming-data-and-enrich`
- Region: `europe-west6` (Zurich)
