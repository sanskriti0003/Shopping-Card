.PHONY: help install run seed clean

help:
	@echo "Available commands:"
	@echo "  make install   - Install Go dependencies"
	@echo "  make run       - Run the backend server"
	@echo "  make seed      - Seed sample items"
	@echo "  make clean     - Clean build artifacts"

install:
	go mod download

run:
	go run main.go

seed:
	go run scripts/seed_items.go

clean:
	go clean



