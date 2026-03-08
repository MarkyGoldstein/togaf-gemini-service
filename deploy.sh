#!/bin/bash
set -e

PROJECT_ID="crm-incoming-data-enrich"
REGION="europe-west6"
SERVICE_NAME="togaf-gemini-service"

echo "=== TOGAF Gemini Service Deployment ==="
echo "Project: $PROJECT_ID"
echo "Region: $REGION"
echo ""

# Check if GEMINI_API_KEY is provided
if [ -z "$GEMINI_API_KEY" ]; then
    echo "Error: GEMINI_API_KEY environment variable not set"
    echo "Usage: GEMINI_API_KEY=your_api_key ./deploy.sh"
    exit 1
fi

# Build and deploy using Cloud Build
echo "Building and deploying to Cloud Run..."

gcloud builds submit . \
    --project=$PROJECT_ID \
    --config=cloudbuild.yaml \
    --substitutions=_GEMINI_API_KEY=$GEMINI_API_KEY \
    --region=$REGION

echo ""
echo "=== Deployed! ==="
echo "Service URL:"
gcloud run services describe $SERVICE_NAME \
    --platform=managed \
    --region=$REGION \
    --project=$PROJECT_ID \
    --format='value(status.url)'
