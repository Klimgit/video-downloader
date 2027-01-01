package dev.klimgit.vdl

import kotlin.test.*

class DownloadTest {
    private val url = "https://www.youtube.com/watch?v=abc&list=xyz"

    @Test fun extractsSharedLink() {
        assertEquals(url, extractLink("Смотри $url сейчас"))
        assertNull(extractLink("--exec foo"))
        assertNull(extractLink("file:///tmp/video"))
    }

    @Test fun singleByDefault() {
        val args = Download(url).arguments()
        assertTrue("--no-playlist" in args)
        assertEquals("1", args[args.indexOf("--playlist-items") + 1])
        assertFalse("--yes-playlist" in args)
    }

    @Test fun playlistAudio() {
        val args = Download(url, Format.MP3, 720, playlist = true).arguments()
        assertTrue("--yes-playlist" in args)
        assertFalse("--playlist-items" in args)
        assertTrue("-x" in args)
        assertEquals("mp3", args[args.indexOf("--audio-format") + 1])
        assertFalse(args.any { "height" in it })
    }

    @Test fun videoLimitsBothStreams() {
        val args = Download(url, Format.MKV, 720).arguments()
        assertEquals("bv*[height<=720]+ba/b[height<=720]", args[args.indexOf("-f") + 1])
        assertEquals("mkv", args[args.indexOf("--remux-video") + 1])
    }

    @Test fun preservesBalancedLinksAndStandalonePunctuation() {
        val link = "https://example.org/video_(2026)"
        assertEquals(link, extractLink(link))
        assertEquals(link, extractLink("Смотри ($link)."))
        assertEquals("$link.", extractLink("  $link.  "))
        assertEquals("$url[x]", extractLink("Смотри [$url[x]]!"))
    }

    @Test fun onlyParsesCompletedPaths() {
        assertEquals("/a b.mp4", YtDlpOutput.path("VDL:/a b.mp4"))
        assertNull(YtDlpOutput.path("[download] VDL:foo"))
        assertNull(YtDlpOutput.path("VDL:"))
        assertTrue(YtDlpOutput.template in Download(url).arguments())
    }

    @Test fun mp4AndM4a() {
        val video = Download(url).arguments()
        assertEquals("mp4", video[video.indexOf("--remux-video") + 1])
        assertEquals("mp4", video[video.indexOf("--merge-output-format") + 1])
        val audio = Download(url, Format.M4A).arguments()
        assertEquals("m4a", audio[audio.indexOf("--audio-format") + 1])
        assertFalse("--remux-video" in audio)
    }
}
