package dev.klimgit.vdl

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.Saver
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

private fun icon(path: String) = ImageVector.Builder("", 24.dp, 24.dp, 24f, 24f)
    .addPath(
        PathParser().parsePathString(path).toNodes(), stroke = SolidColor(Color.White),
        strokeLineWidth = 1.8f, strokeLineCap = StrokeCap.Round, strokeLineJoin = StrokeJoin.Round,
    ).build()

private val clipboard = icon("M9 5H5V21H19V5H15 M9 3H15V7H9Z M9 12H15 M9 16H13")
private val close = icon("M6 6L18 18 M18 6L6 18")
private val folder = icon("M3 5H9L11 7H21V19H3Z")
private val open = icon("M9 6L15 12L9 18")
private val download = icon("M12 3V15 M7 10L12 15L17 10 M4 16V20H20V16")

private val glass = Color.White.copy(alpha = .085f)
private val muted = Color(0xffbdbdbd)
private val shape = RoundedCornerShape(18.dp)

private val formatSaver = Saver<Format, String>(save = { it.name }, restore = Format::valueOf)
private val heights = listOf(null, 1080, 720, 480)

@Composable
fun DownloadScreen(
    initialUrl: String,
    status: Status,
    paste: () -> String,
    start: (Download) -> Unit,
    cancel: () -> Unit,
    openDownloads: () -> Unit,
) {
    var text by rememberSaveable(initialUrl) { mutableStateOf(initialUrl) }
    var format by rememberSaveable(stateSaver = formatSaver) { mutableStateOf(Format.MP4) }
    var quality by rememberSaveable { mutableStateOf<Int?>(null) }
    var playlist by rememberSaveable { mutableStateOf(false) }
    val url = extractLink(text)
    val enabled = status !is Status.Running

    DownloadLayout {
        UrlInput(text, playlist, enabled, paste, { text = it }, { playlist = it })
        if (text.isNotBlank() && url == null) Text("Вставьте ссылку с http:// или https://")
        FormatSelector(format, enabled) { format = it }
        if (!format.audio) QualitySelector(quality, enabled) { quality = it }
        DownloadsFolder(openDownloads)
        DownloadProgress(status)
        DownloadButton(status, url != null, cancel) {
            if (url != null) start(Download(url, format, quality, playlist))
        }
    }
}

@Composable
private fun DownloadLayout(content: @Composable ColumnScope.() -> Unit) {
    MaterialTheme(colorScheme = darkColorScheme(
        primary = Color.White, onPrimary = Color.Black, onSurface = Color.White,
        secondaryContainer = Color.DarkGray, surface = Color(0xff171717), onSurfaceVariant = muted, outline = muted,
    )) {
        Surface(color = Color.Black, contentColor = Color.White) {
            Column(
                Modifier.fillMaxSize()
                    .background(Brush.verticalGradient(listOf(Color(0xff232323), Color.Black)))
                    .safeDrawingPadding().imePadding().verticalScroll(rememberScrollState())
                    .padding(20.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp),
                content = content,
            )
        }
    }
}

@Composable
private fun UrlInput(
    text: String,
    playlist: Boolean,
    enabled: Boolean,
    paste: () -> String,
    onText: (String) -> Unit,
    onPlaylist: (Boolean) -> Unit,
) {
    Column(Modifier.clip(shape).background(glass)) {
        TextField(
            value = text, onValueChange = onText, enabled = enabled,
            placeholder = { Text("Ссылка на видео") }, maxLines = 3,
            modifier = Modifier.fillMaxWidth(),
            colors = TextFieldDefaults.colors(
                focusedContainerColor = Color.Transparent, unfocusedContainerColor = Color.Transparent,
                focusedIndicatorColor = muted, unfocusedIndicatorColor = glass,
            ),
            trailingIcon = {
                IconButton(enabled = enabled, onClick = {
                    onText(if (text.isBlank()) paste() else "")
                }) {
                    if (text.isBlank()) Icon(clipboard, "Вставить")
                    else Icon(close, "Очистить")
                }
            },
        )
        Row(
            Modifier.fillMaxWidth().toggleable(playlist, enabled, Role.Checkbox, onPlaylist)
                .padding(horizontal = 16.dp).heightIn(min = 48.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Checkbox(playlist, null)
            Spacer(Modifier.width(10.dp))
            Text("Весь плейлист", fontSize = 14.sp)
        }
    }
}

@Composable
private fun FormatSelector(format: Format, enabled: Boolean, select: (Format) -> Unit) {
    Options(listOf("Видео", "Аудио"), if (format.audio) 1 else 0, enabled) {
        select(if (it == 0) Format.MP4 else Format.MP3)
    }
    val formats = Format.entries.filter { it.audio == format.audio }
    Options(formats.map { it.name }, formats.indexOf(format), enabled) { select(formats[it]) }
}

@Composable
private fun QualitySelector(quality: Int?, enabled: Boolean, select: (Int?) -> Unit) {
    Text("Качество до", color = muted, fontSize = 14.sp)
    val labels = heights.map { it?.let { height -> "${height}p" } ?: "Макс." }
    Options(labels, heights.indexOf(quality), enabled) { select(heights[it]) }
}

@Composable
private fun DownloadsFolder(openDownloads: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().clip(shape).clickable(onClick = openDownloads)
            .padding(vertical = 12.dp, horizontal = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(folder, null)
        Text("Загрузки / VDL", Modifier.padding(start = 12.dp).weight(1f))
        Icon(open, "Открыть загрузки", tint = muted)
    }
}

@Composable
private fun DownloadProgress(status: Status) {
    when (status) {
        is Status.Running -> {
            val percent = status.percent
            if (percent == null) LinearProgressIndicator(Modifier.fillMaxWidth())
            else LinearProgressIndicator({ percent / 100f }, Modifier.fillMaxWidth())
        }
        is Status.Saved -> {
            Text("Сохранено файлов: ${status.count}")
            status.warning?.let { Text("Часть файлов не удалось сохранить. $it") }
        }
        is Status.Failed -> Text(status.reason)
        Status.Idle -> Unit
    }
}

@Composable
private fun DownloadButton(status: Status, enabled: Boolean, cancel: () -> Unit, start: () -> Unit) {
    val running = status is Status.Running
    Button(
        onClick = if (running) cancel else start,
        enabled = running || enabled,
        modifier = Modifier.fillMaxWidth().height(56.dp), shape = shape,
    ) {
        Icon(if (running) close else download, null)
        Spacer(Modifier.width(8.dp))
        val percent = (status as? Status.Running)?.percent
        Text(if (running) "Отменить" + (percent?.let { " · $it%" } ?: "") else "Скачать",
            fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
    }
}

@Composable
private fun Options(labels: List<String>, selected: Int, enabled: Boolean, select: (Int) -> Unit) {
    Row(Modifier.fillMaxWidth().clip(shape).background(glass).padding(4.dp).selectableGroup()) {
        labels.forEachIndexed { index, label ->
            val active = selected == index
            Box(
                Modifier.weight(1f).heightIn(min = 48.dp).clip(RoundedCornerShape(14.dp))
                    .background(if (active) Color.White else Color.Transparent)
                    .selectable(active, enabled, Role.RadioButton) { if (!active) select(index) },
                contentAlignment = Alignment.Center,
            ) {
                Text(label, color = if (active) Color.Black else muted, fontSize = 14.sp)
            }
        }
    }
}
