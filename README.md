# TOGAF Gemini Service

HTTP service that generates TOGAF enterprise architecture analyses using Google Gemini API.

## Endpoints

- `GET /health` - Health check
- `POST /analyze` - Generate TOGAF analysis

## Request

```json
{
  "company_name": "PackSys Global AG",
  "industry": "Manufacturing / Industrial Machinery"
}
```

## Response

```json
{
  "analysis": "# TOGAF Analysis - ...\n\n## Company Overview\n..."
}
```

## Environment Variables

- `GEMINI_API_KEY` - Google Gemini API key (required)
- `PORT` - Server port (default: 8080)

## Run Locally

```bash
export GEMINI_API_KEY=your_api_key
go run main.go
```

## Docker

```bash
docker build -t togaf-gemini-service .
docker run -p 8080:8080 -e GEMINI_API_KEY=your_api_key togaf-gemini-service
```

## Deploy to Cloud Run

```bash
gcloud run deploy togaf-gemini-service \
  --source . \
  --region europe-west6 \
  --set-env-vars GEMINI_API_KEY=your_api_key
```
