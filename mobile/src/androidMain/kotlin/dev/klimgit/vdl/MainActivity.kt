package dev.klimgit.vdl

import android.app.DownloadManager
import android.content.ClipboardManager
import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory

class MainActivity : ComponentActivity() {
    private val model by viewModels<DownloadViewModel> {
        viewModelFactory {
            initializer { DownloadViewModel(AndroidDownloader(applicationContext)) }
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge(SystemBarStyle.dark(0), SystemBarStyle.dark(0))
        val shared = intent.getStringExtra(Intent.EXTRA_TEXT)?.let(::extractLink).orEmpty()
        setContent {
            val status by model.status.collectAsStateWithLifecycle()
            DownloadScreen(
                initialUrl = shared,
                status = status,
                paste = {
                    getSystemService(ClipboardManager::class.java)
                        .primaryClip?.getItemAt(0)?.text?.toString().orEmpty()
                },
                start = model::start,
                cancel = model::cancel,
                openDownloads = { startActivity(Intent(DownloadManager.ACTION_VIEW_DOWNLOADS)) },
            )
        }
    }
}
