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

# Однократная настройка подписи APK для GitHub Releases
android-signing:
    #!/usr/bin/env bash
    set -euo pipefail
    umask 077
    repo=$(gh repo view --json nameWithOwner --jq .nameWithOwner)
    secrets=$(gh secret list -R "$repo" --json name --jq '.[].name')
    if grep -qx ANDROID_KEYSTORE_BASE64 <<< "$secrets"; then
        echo "Ключ подписи уже настроен в $repo. Замена отменена."
        exit 1
    fi
    key="$HOME/.config/vdl/android-release.p12"
    mkdir -p "$(dirname "$key")"
    read -rsp "Пароль ключа подписи для $repo (минимум 6 символов): " password
    echo
    export password
    if [[ ! -f "$key" ]]; then
        keytool -genkeypair -keystore "$key" -storetype PKCS12 -storepass:env password \
            -alias vdl -keyalg RSA -keysize 3072 -validity 10000 -dname "CN=VDL"
    fi
    keytool -list -keystore "$key" -storepass:env password -alias vdl >/dev/null
    printf '%s' "$password" | gh secret set ANDROID_KEYSTORE_PASSWORD -R "$repo"
    base64 < "$key" | tr -d '\n\r' | gh secret set ANDROID_KEYSTORE_BASE64 -R "$repo"
    echo "Сохраните резервную копию $key и пароль для следующих версий."
