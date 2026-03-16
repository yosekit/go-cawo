#!/bin/bash

set -e

BASE_URL="http://localhost:8080/api/v1"

echo "========================================"
echo "CAWO API Test Script"
echo "========================================"
echo ""

echo "1. Health Check"
echo "----------------------------------------"
curl -s "$BASE_URL/health" | jq
echo ""
read -p "Press Enter to continue..."
echo ""

echo "2. Create a batch job (ML Training)"
echo "----------------------------------------"
JOB_RESPONSE=$(curl -s -X POST "$BASE_URL/jobs" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "ml-training",
    "type": "batch",
    "resources": {
      "cpu": 4,
      "ram_mb": 8192
    },
    "duration_minutes": 120
  }')

echo "$JOB_RESPONSE" | jq
JOB_ID=$(echo "$JOB_RESPONSE" | jq -r '.job_id')
echo ""
read -p "Press Enter to continue..."
echo ""

echo "3. Create another job (Video Encoding)"
echo "----------------------------------------"
curl -s -X POST "$BASE_URL/jobs" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "video-encoding",
    "type": "batch",
    "resources": {
      "cpu": 8,
      "ram_mb": 16384
    },
    "duration_minutes": 60,
    "constraints": {
      "max_carbon_intensity": 150
    }
  }' | jq
echo ""
read -p "Press Enter to continue..."
echo ""

echo "4. Get job details"
echo "----------------------------------------"
curl -s "$BASE_URL/jobs/$JOB_ID" | jq
echo ""
read -p "Press Enter to continue..."
echo ""

echo "5. List all jobs"
echo "----------------------------------------"
curl -s "$BASE_URL/jobs?limit=10" | jq
echo ""
read -p "Press Enter to continue..."
echo ""

echo "6. Get recommendations (without creating job)"
echo "----------------------------------------"
curl -s -X POST "$BASE_URL/recommendations" \
  -H "Content-Type: application/json" \
  -d '{
    "resources": {
      "cpu": 16,
      "ram_mb": 32768
    },
    "duration_minutes": 240
  }' | jq
echo ""
read -p "Press Enter to continue..."
echo ""

echo "7. Get recommendations with constraints"
echo "----------------------------------------"
curl -s -X POST "$BASE_URL/recommendations" \
  -H "Content-Type: application/json" \
  -d '{
    "resources": {
      "cpu": 4,
      "ram_mb": 8192
    },
    "duration_minutes": 120,
    "constraints": {
      "preferred_regions": ["NO", "SE", "FR"]
    }
  }' | jq
echo ""

echo "========================================"
echo "API Test completed!"
echo "========================================"
echo ""
echo "Try these commands yourself:"
echo "  curl $BASE_URL/health"
echo "  curl $BASE_URL/jobs"
echo "  curl -X POST $BASE_URL/jobs -H 'Content-Type: application/json' -d '{...}'"
