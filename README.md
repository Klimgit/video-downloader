# vdl

Загрузчик видео и аудио на Go с графическим интерфейсом на Wails, React и TypeScript и отдельной CLI для ПК и приложением на Kotlin-multiplatform для Android/IOS. Использует установленные в системе yt-dlp и FFmpeg. Работает со ссылками YouTube, VK Видео, Instagram и TikTok, которые умеет обрабатывать ваша версия yt-dlp.

## Скачать

[GitHub Releases](https://github.com/Klimgit/video-downloader/releases) и выберите файл в разделе **Assets**.

## Сборка приложения

```sh
brew install go just node yt-dlp ffmpeg deno
just desktop
```

## Консольная версия

Для сборки нужен Go 1.25.1 или новее.

```sh
brew install go just yt-dlp ffmpeg deno
just build
./bin/vdl doctor
./bin/vdl
```

Для установки команды в каталог Go используйте `go install ./cmd/vdl`. Добавьте `$(go env GOPATH)/bin` в PATH, если он ещё не там. На Windows  `go build -o vdl.exe ./cmd/vdl`.

## Примеры

В терминале запуск без аргументов открывает меню. В скриптах используйте команды с явно указанными URL. Ссылки с символом `&` заключайте в кавычки.

```sh
vdl info "URL"
vdl formats "URL"
vdl d "URL" -q 1080p -f mp4 -o ~/Downloads
vdl d "URL" -q 4k -f mkv --strict-quality
vdl d "URL" --subtitles ru,en --embed-subs --metadata --thumbnail
vdl audio "URL" -f mp3 -b 320k
vdl a "URL" -f original
vdl info "URL" -p
vdl d "URL" -p --items 1,3,5-10
vdl a "URL" --playlist -f opus
vdl d --batch urls.txt --concurrency 2 --archive video.txt
vdl d "URL" --json
vdl d "URL1" "URL2" --concurrency 2 --progress-json
vdl d --help
```
