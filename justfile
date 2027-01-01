build:
	go build -trimpath -o bin/vdl ./cmd/vdl

test:
	go test ./...

check: test
	go vet ./...
	test -z "$(gofmt -l main.go cmd internal)"
	go run github.com/wailsapp/wails/v2/cmd/wails@v2.11.0 generate module
	cd frontend && npm ci --no-audit --no-fund && npm run check

desktop:
	go run github.com/wailsapp/wails/v2/cmd/wails@v2.11.0 build

dev:
	go run github.com/wailsapp/wails/v2/cmd/wails@v2.11.0 dev

android:
    cd mobile && ./gradlew testDebugUnitTest assembleDebug
