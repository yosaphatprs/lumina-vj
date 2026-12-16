.PHONY: install dev-backend dev-frontend build build-win clean

install:
	go mod tidy
	cd frontend && npm install

dev-backend:
	go run .

dev-frontend:
	cd frontend && npm run dev

build:
	cd frontend && npm run build
	go build -tags embed -ldflags="-s -w" -o lumina-vj .

build-win:
	cd frontend && npm run build
	GOOS=windows GOARCH=amd64 go build -tags embed -ldflags="-s -w" -o lumina-vj.exe .

clean:
	rm -rf lumina-vj lumina-vj.exe frontend/dist
