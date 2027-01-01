package dev.klimgit.vdl

fun interface Downloader {
    suspend fun download(item: Download, progress: (Int?) -> Unit): Status.Saved
}

sealed interface Status {
    data object Idle : Status
    data class Running(val percent: Int? = null) : Status
    data class Saved(val count: Int, val warning: String? = null) : Status
    data class Failed(val reason: String) : Status
}
