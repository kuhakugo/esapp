#!/bin/bash

set -e

echo "Building Go application..."
go build -o main ./cmd/server

echo "Building Docker images..."
docker-compose build

echo "Starting services..."
docker-compose up -d postgres redis elasticsearch

echo "Waiting for services to be ready..."
sleep 30

echo "Running application..."
docker-compose up -d app

echo "Services are up and running!"
echo "Application: http://localhost:8080"
echo "Elasticsearch: http://localhost:9200"
echo "Kibana: http://localhost:5601"
echo "Grafana: http://localhost:3000"
echo "Prometheus: http://localhost:9090"

echo "To view logs:"
echo "docker-compose logs -f app"

echo "To stop services:"
echo "docker-compose down"