# Third-party tools bundled with VDL Desktop

The tools run as separate programs. Their versions, original download URLs and
SHA-256 digests are recorded in build/tools.json in the VDL source tree.

- yt-dlp 2026.12.12 — https://github.com/yt-dlp/yt-dlp/tree/2026.12.12
  The source is released under the Unlicense. The bundled PyInstaller
  executables include GPLv3+ components. See GPL-3.0.txt and yt-dlp.txt.
- Deno 2.9.10 — https://github.com/denoland/deno/tree/v2.9.10
  See Deno.txt for the MIT license.
- FFmpeg and FFprobe — https://github.com/eugeneware/ffmpeg-static/releases/tag/b6.1.1
  Static builds include GPL components. See GPL-3.0.txt. The FFmpeg project
  provides source releases at https://ffmpeg.org/releases/ and the corresponding
  build providers publish configuration and source information:
  - Windows x64, 6.1.1: https://www.gyan.dev/ffmpeg/builds/
  - Linux x64, 7.0.2: https://johnvansickle.com/ffmpeg/
  - macOS x64, 8.0: https://evermeet.cx/ffmpeg/
  - macOS ARM64, 6.0: https://osxexperts.net/

The macOS package combines the original architecture slices with lipo and
uses ad hoc code signing. See build/bundle.py for the packaging steps.
