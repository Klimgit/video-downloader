package dev.klimgit.vdl

import android.content.Context
import com.yausername.ffmpeg.FFmpeg
import com.yausername.youtubedl_android.YoutubeDL
import com.yausername.youtubedl_android.YoutubeDLRequest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.runInterruptible
import kotlinx.coroutines.withContext
import java.io.File
import java.util.UUID

class AndroidDownloader(private val context: Context) : Downloader {
    private val writer = MediaStoreWriter(context.contentResolver)

    override suspend fun download(item: Download, progress: (Int?) -> Unit) = withContext(Dispatchers.IO) {
        YoutubeDL.init(context)
        FFmpeg.init(context)
        val id = UUID.randomUUID().toString()
        val folder = File(context.cacheDir, id).apply { mkdir() }
        try {
            val request = YoutubeDLRequest(item.url)
                .addCommands(item.arguments())
                .addOption("-o", "$folder/%(title).120B [%(id)s].%(ext)s")
            saveCompleted(folder, writer::save) { onLine ->
                runInterruptible {
                    YoutubeDL.execute(request, id, false) { percent, _, line ->
                        onLine(line)
                        progress(percent.takeIf { it >= 0 }?.toInt())
                    }
                }
                progress(null)
            }
        } finally {
            folder.deleteRecursively()
        }
    }
}

internal suspend fun saveCompleted(
    folder: File,
    save: suspend (File) -> Unit,
    execute: suspend ((String) -> Unit) -> Unit,
): Status.Saved {
    val paths = linkedSetOf<String>()
    var failure: Exception? = null
    try {
        execute { line -> YtDlpOutput.path(line)?.let(paths::add) }
    } catch (e: CancellationException) {
        throw e
    } catch (e: Exception) {
        failure = e
    }

    val root = folder.canonicalFile
    var saved = 0
    for (path in paths) {
        currentCoroutineContext().ensureActive()
        try {
            val file = File(path).canonicalFile
            check(file.parentFile == root && file.isFile) { "Файл недоступен" }
            save(file)
            saved++
            file.delete()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            failure = e
        }
    }
    if (saved == 0) throw failure ?: error("Нет доступных файлов для этой ссылки")
    return Status.Saved(saved, failure?.let { it.message?.trim()?.takeLast(300) ?: "Ошибка загрузки" })
}
