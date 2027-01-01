package dev.klimgit.vdl

import kotlinx.coroutines.*
import kotlinx.coroutines.test.*
import kotlin.test.*

@OptIn(ExperimentalCoroutinesApi::class)
class DownloadViewModelTest {
    private val item = Download("https://example.org/video")

    @BeforeTest fun setup() = Dispatchers.setMain(UnconfinedTestDispatcher())
    @AfterTest fun teardown() = Dispatchers.resetMain()

    @Test fun rejectsSecondStartAndReturnsToIdleOnCancel() = runTest {
        var calls = 0
        val model = DownloadViewModel { _, progress ->
            calls++
            progress(42)
            awaitCancellation()
        }
        model.start(item)
        model.start(item)
        assertEquals(1, calls)
        assertEquals(Status.Running(42), model.status.value)
        model.cancel()
        assertEquals(Status.Idle, model.status.value)
    }

    @Test fun canRetryAfterFailure() = runTest {
        var attempts = 0
        val model = DownloadViewModel { _, _ ->
            if (++attempts == 1) error("offline")
            Status.Saved(1)
        }
        model.start(item)
        assertEquals(Status.Failed("offline"), model.status.value)
        model.start(item)
        assertEquals(Status.Saved(1), model.status.value)
    }
}
