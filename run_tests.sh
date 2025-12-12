#!/bin/bash
set -e

# Build the tool first (optional, but ensures we test latest)
# go build -o dkg ./cmd/dkg

echo "--- Running Shamir Secret Sharing Tests ---"

echo "Test 1: Small secret, k=3, n=5"
go run ./cmd/dkg test -secret 12345 -k 3 -n 5
echo ""

echo "Test 2: Large secret (P-256 field size), k=2, n=3"
# Use a large number somewhat close to the limit but safe
go run ./cmd/dkg test -secret 999999999999999999999999999999999999999999 -k 2 -n 3
echo ""

echo "Test 3: k=n case (k=4, n=4)"
go run ./cmd/dkg test -secret 42 -k 4 -n 4
echo ""

echo "Test 4: Random Tests & Zero Secret & Negative Tests"
echo "Running 5 iterations with random secrets..."
go run ./cmd/dkg test -random-tests 5 -k 3 -n 5
echo ""

echo "--- All Tests Completed ---"
