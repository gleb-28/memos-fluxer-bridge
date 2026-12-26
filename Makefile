.PHONY: fmt docker-build docker-up docker-down deploy

# Formatting
fmt: 
	go fmt	

# Docker commands
docker-build:
	@echo "🐳 Building Docker image..."
	docker compose build memos-fluxer-bridge

docker-up:
	@echo "🚀 Starting containers..."
	docker compose up -d

docker-down:
	@echo "🛑 Stopping containers..."
	docker compose down

# Deploy
deploy: 
	./deploy/deploy.sh
