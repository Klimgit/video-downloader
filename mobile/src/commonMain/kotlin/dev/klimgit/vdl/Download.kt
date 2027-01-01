package dev.klimgit.vdl

enum class Format(val audio: Boolean) {
    MP4(false), MKV(false), MP3(true), M4A(true)
}

data class Download(
    val url: String,
    val format: Format = Format.MP4,
    val height: Int? = null,
    val playlist: Boolean = false,
) {
    fun arguments(): List<String> = buildList {
        addAll(listOf("--newline", "--no-simulate", "--progress", "--print", YtDlpOutput.template))
        if (playlist) add("--yes-playlist")
        else addAll(listOf("--no-playlist", "--playlist-items", "1"))

        val ext = format.name.lowercase()
        if (format.audio) {
            addAll(listOf("-f", "ba/b", "-x", "--audio-format", ext, "--audio-quality", "192K"))
        } else {
            val limit = height?.let { "[height<=$it]" }.orEmpty()
            addAll(listOf("-f", "bv*$limit+ba/b$limit", "--merge-output-format", ext, "--remux-video", ext))
            if (format == Format.MP4) addAll(listOf("-S", "vcodec:h264,acodec:aac"))
        }
    }
}

private val link = Regex("""https?://[^\s/]+(?:/[^\s]*)?""", RegexOption.IGNORE_CASE)

fun extractLink(text: String): String? {
    val input = text.trim()
    val url = link.find(input)?.value ?: return null
    if (url == input) return url

    var result = url.trimEnd('.', ',', '!', ';', '»', '"')
    while (true) {
        val close = result.lastOrNull()
        val open = when (close) {
            ')' -> '('
            ']' -> '['
            else -> break
        }
        if (result.count { it == close } <= result.count { it == open }) break
        result = result.dropLast(1)
    }
    return result
}

internal object YtDlpOutput {
    private const val prefix = "VDL:"
    const val template = "after_move:${prefix}%(filepath)s"

    fun path(line: String): String? =
        line.takeIf { it.startsWith(prefix) }?.removePrefix(prefix)?.takeIf { it.isNotBlank() }
}
