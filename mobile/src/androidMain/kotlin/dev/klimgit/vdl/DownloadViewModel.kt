package dev.klimgit.vdl

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class DownloadViewModel(private val downloader: Downloader) : ViewModel() {
    private var task: Job? = null
    private val _status = MutableStateFlow<Status>(Status.Idle)
    val status = _status.asStateFlow()

    fun start(item: Download) {
        if (task?.isCompleted == false) return
        task = viewModelScope.launch {
            _status.value = Status.Running()
            _status.value = try {
                downloader.download(item) { _status.value = Status.Running(it) }
            } catch (e: CancellationException) {
                _status.value = Status.Idle
                throw e
            } catch (e: Exception) {
                Status.Failed(e.message?.trim()?.takeLast(300) ?: "Не удалось скачать файл")
            }
        }
    }

    fun cancel() { task?.cancel() }
}
