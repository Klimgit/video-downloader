package dev.klimgit.vdl

import android.content.ContentResolver
import android.content.ContentValues
import android.os.Environment
import android.provider.MediaStore.Downloads
import android.webkit.MimeTypeMap
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import java.io.File

internal class MediaStoreWriter(private val resolver: ContentResolver) {
    suspend fun save(file: File) {
        val values = ContentValues().apply {
            put(Downloads.DISPLAY_NAME, file.name)
            put(Downloads.RELATIVE_PATH, "${Environment.DIRECTORY_DOWNLOADS}/VDL")
            put(Downloads.MIME_TYPE, MimeTypeMap.getSingleton().getMimeTypeFromExtension(file.extension))
            put(Downloads.IS_PENDING, 1)
        }
        val uri = resolver.insert(Downloads.EXTERNAL_CONTENT_URI, values)
            ?: error("Не удалось создать файл в Загрузках")
        withPendingEntry(rollback = { resolver.delete(uri, null, null) }) {
            checkNotNull(resolver.openOutputStream(uri)).use { output ->
                file.inputStream().use { input ->
                    val buffer = ByteArray(128 * 1024)
                    while (true) {
                        currentCoroutineContext().ensureActive()
                        val length = input.read(buffer)
                        if (length < 0) break
                        output.write(buffer, 0, length)
                    }
                }
            }
            values.clear()
            values.put(Downloads.IS_PENDING, 0)
            check(resolver.update(uri, values, null, null) == 1) { "Не удалось сохранить файл" }
        }
    }
}

internal inline fun withPendingEntry(rollback: () -> Unit, publish: () -> Unit) {
    try {
        publish()
    } catch (error: Exception) {
        runCatching(rollback).exceptionOrNull()?.let(error::addSuppressed)
        throw error
    }
}
