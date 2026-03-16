#!/bin/bash

set -e

echo "========================================"
echo "CAWO Demo - Mock Mode"
echo "========================================"
echo ""

if [ ! -f "./bin/cawo" ]; then
    echo "Building CAWO..."
    make build
    echo ""
fi

echo "1. List available regions"
echo "----------------------------------------"
./bin/cawo regions --mock
echo ""
read -p "Press Enter to continue..."
echo ""

echo "2. Check carbon intensity for Norway (greenest)"
echo "----------------------------------------"
./bin/cawo carbon --region NO --mock
echo ""
read -p "Press Enter to continue..."
echo ""

echo "3. Check carbon intensity for India (high carbon)"
echo "----------------------------------------"
./bin/cawo carbon --region IN-NO --mock
echo ""
read -p "Press Enter to continue..."
echo ""

echo "4. Compare European regions"
echo "----------------------------------------"
./bin/cawo compare --regions NO,SE,FI,FR,GB,DE,PL --mock
echo ""
read -p "Press Enter to continue..."
echo ""

echo "5. Compare global regions"
echo "----------------------------------------"
./bin/cawo compare --regions NO,DE,US-CAL-CISO,JP,SG,AU-NSW,BR-CS,IN-NO --mock
echo ""

echo "========================================"
echo "Demo completed!"
echo "========================================"
echo ""
echo "Try these commands yourself:"
echo "  ./bin/cawo carbon --region <CODE> --mock"
echo "  ./bin/cawo compare --regions <CODE1>,<CODE2>,... --mock"
echo "  ./bin/cawo regions --mock"
echo ""
echo "Remove --mock flag to use real API (requires ELECTRICITY_MAPS_API_KEY)"
