#!/bin/bash

set -e

echo "Running tests..."
go test -v -race -coverprofile=coverage.out ./...

echo "Checking code coverage..."
go tool cover -html=coverage.out -o coverage.html

echo "Running linter..."
golangci-lint run

echo "Running security scan..."
gosec ./...

echo "Building application..."
go build -o main ./cmd/server

echo "All checks passed!"