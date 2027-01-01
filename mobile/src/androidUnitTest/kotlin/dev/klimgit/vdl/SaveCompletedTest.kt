package dev.klimgit.vdl

import java.io.File
import java.io.IOException
import kotlin.io.path.createTempDirectory
import kotlin.test.*
import kotlinx.coroutines.test.runTest

class SaveCompletedTest {
    private val folder = createTempDirectory().toFile().canonicalFile
    private val first = File(folder, "first.mp4").apply { writeText("video") }

    @AfterTest fun cleanup() { folder.deleteRecursively() }

    @Test fun preservesCompletedItemWhenNextVideoIsUnavailable() = runTest {
        val saved = mutableListOf<File>()
        val result = saveCompleted(folder, { saved.add(it) }) { line ->
            line("[download] 100%")
            line("VDL:$first")
            line("VDL:$first")
            error("Video unavailable")
        }
        assertEquals(listOf(first), saved)
        assertEquals(Status.Saved(1, "Video unavailable"), result)
    }

    @Test fun rollsBackFailedWriteAndContinues() = runTest {
        var rolledBack = false
        val second = File(folder, "second.mp4").apply { createNewFile() }
        val result = saveCompleted(folder, { file ->
            withPendingEntry({ rolledBack = true }) {
                if (file == first) throw IOException("write failed")
            }
        }) { line ->
            line("VDL:$first")
            line("VDL:$second")
        }
        assertTrue(rolledBack)
        assertEquals(Status.Saved(1, "write failed"), result)
        assertFalse(second.exists())
    }

    @Test fun neverSavesOutsideWorkingDirectory() = runTest {
        val child = File(folder, "child").apply { mkdir() }
        assertFailsWith<IllegalStateException> {
            saveCompleted(child, { fail("escaped working directory") }) { line ->
                line("VDL:$child/../first.mp4")
            }
        }
        assertTrue(first.exists())
    }
}
