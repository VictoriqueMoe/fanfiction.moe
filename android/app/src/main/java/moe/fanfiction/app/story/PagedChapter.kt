package moe.fanfiction.app.story

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Image
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.movableContentOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.listSaver
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.TransformOrigin
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.layer.GraphicsLayer
import androidx.compose.ui.graphics.layer.drawLayer
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.PointerType
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalFontFamilyResolver
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.platform.LocalLocaleList
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.TextMeasurer
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.dp
import coil3.SingletonImageLoader
import coil3.request.ImageRequest
import kotlin.math.abs
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.ruledPaper

private const val TURN_MS = 700
private const val SHADE = 0.85f
private const val SHADE_REACH = 0.7f
private const val PERSPECTIVE = 2400
private const val CAMERA_UNIT = 72
private const val SWIPE_DISTANCE = 10
private const val SWIPE_SPEED = 0.3f
private const val EM = 16
private val turnEasing = CubicBezierEasing(0.45f, 0.05f, 0.25f, 1f)
val paperMargin = (1.5f * EM).dp
val paperStart = (2.3f * EM).dp
val paperEnd = (1.1f * EM).dp
val paperTop = (1.2f * EM).dp
private val paperBottom = EM.dp

class Turning(val from: Int?, val image: ImageBitmap?, val forward: Boolean)

private fun lineOf(set: PageSet, leaf: Int, char: Int): Int {
    val layout = set.pieces.getOrNull(leaf)?.layout ?: return 0

    return layout.getLineForOffset(char.coerceIn(0, layout.layoutInput.text.length))
}

@Stable
class Pager(private val scope: CoroutineScope, leaf: Int, char: Int, atEnd: Boolean, entering: Turning? = null) {
    private var playing: Job? = null

    var set by mutableStateOf<PageSet?>(null)
        private set
    var leaf by mutableIntStateOf(leaf)
        private set
    var char by mutableIntStateOf(char)
        private set
    var atEnd by mutableStateOf(atEnd)
        private set
    var turning by mutableStateOf(entering)
        private set

    val progress = Animatable(0f)
    val shown by derivedStateOf { set?.let { pageHolding(it.pages, this.leaf, lineOf(it, this.leaf, this.char)) } ?: 0 }
    val pages by derivedStateOf { maxOf(1, set?.pages?.size ?: 1) }
    val part by derivedStateOf { set?.pieces?.getOrNull(this.leaf)?.piece?.part }

    init {
        entering?.let(::play)
    }

    fun use(next: PageSet, part: Int) {
        val last = next.pages.lastOrNull()?.firstOrNull()

        if (atEnd && last != null) {
            place(next, last)
        } else if (next.pieces.getOrNull(leaf)?.piece?.part != part) {
            leaf = firstPieceOf(next.pieces.map { it.piece }, part)
            char = 0
        }

        set = next
    }

    fun turn(by: Int): Boolean {
        val now = set ?: return false
        val target = shown + by

        if (target !in now.pages.indices) {
            return false
        }

        show(now, target)

        return true
    }

    fun goTo(page: Int) {
        val now = set ?: return
        val target = (page - 1).coerceIn(0, now.pages.lastIndex)

        if (target != shown) {
            show(now, target)
        }
    }

    private fun show(now: PageSet, target: Int) {
        val from = shown

        atEnd = false
        place(now, now.pages[target].first())
        play(Turning(from, null, target > from))
    }

    private fun place(now: PageSet, slice: Slice) {
        (val piece = leaf, val from) = slice

        leaf = piece
        char = now.pieces[piece].layout?.getLineStart(from) ?: 0
    }

    private fun play(next: Turning) {
        playing?.cancel()
        turning = next
        playing = scope.launch {
            progress.snapTo(0f)
            progress.animateTo(1f, tween(TURN_MS, easing = turnEasing))
            turning = null
        }
    }
}

@Composable
fun rememberPager(chapter: Int, atEnd: Boolean, entering: () -> Entrance?): Pager {
    val scope = rememberCoroutineScope()

    return rememberSaveable(
        chapter,
        saver = listSaver(save = { listOf(it.leaf, it.char) }, restore = { [leaf, char] -> Pager(scope, leaf, char, false) }),
    ) {
        Pager(scope, 0, 0, atEnd, entering()?.let { (val page, val forward) -> Turning(null, page, forward) })
    }
}

@Composable
private fun pictureSizes(pieces: List<Piece>?): Map<String, IntSize> {
    val context = LocalContext.current
    val sizes = remember(pieces) { mutableStateMapOf<String, IntSize>() }

    LaunchedEffect(pieces) {
        val unsized = pieces.orEmpty()
            .asSequence()
            .filterIsInstance<Piece.Picture>()
            .map { it.picture }
            .filter { (val width, val height) -> width == null || height == null }
            .map { it.url }
            .distinct()
            .toList()

        for (url in unsized) {
            val image = SingletonImageLoader.get(context).execute(ImageRequest.Builder(context).data(url).build()).image

            if (image != null && image.width > 0 && image.height > 0) {
                sizes[url] = IntSize(image.width, image.height)
            }
        }
    }

    return sizes
}

@Composable
private fun Sheet(content: @Composable () -> Unit) {
    Box(
        contentAlignment = Alignment.TopCenter,
        modifier = Modifier
            .fillMaxSize()
            .ruledPaper(margin = paperMargin, top = false, bottom = false)
            .padding(start = paperStart, top = paperTop, end = paperEnd, bottom = paperBottom),
    ) {
        content()
    }
}

@Composable
private fun Leaf(pager: Pager, forward: Boolean, content: @Composable () -> Unit) {
    (val paper, val softShadow) = Site.colours

    Box(
        Modifier
            .fillMaxSize()
            .graphicsLayer {
                val turned = pager.progress.value

                transformOrigin = TransformOrigin(0f, 0.5f)
                rotationY = if (forward) -180f * turned else -180f * (1 - turned)
                cameraDistance = PERSPECTIVE * density / CAMERA_UNIT
            }
            .drawWithContent {
                val turned = pager.progress.value
                val facing = if (forward) turned < 0.5f else turned > 0.5f

                if (facing) {
                    drawContent()
                } else {
                    drawRect(paper)
                }

                drawRect(
                    brush = Brush.horizontalGradient(0f to softShadow, SHADE_REACH to Color.Transparent),
                    alpha = SHADE * (1 - abs(2 * turned - 1)),
                )
            },
    ) {
        content()
    }
}

@Composable
fun PagedPaper(
    pager: Pager,
    parts: List<Part>?,
    style: TextStyle,
    lineWidth: Dp?,
    part: Int,
    snapshot: GraphicsLayer,
    onTurn: (Int) -> Unit,
    modifier: Modifier = Modifier,
) {
    val density = LocalDensity.current
    val resolver = LocalFontFamilyResolver.current
    val direction = LocalLayoutDirection.current
    val muted = Site.colours.muted
    val look = pageLook(style)
    val resources = LocalResources.current
    val pieces = remember(parts, resources) { parts?.let { piecesOf(it, resources) } }
    val sizes = pictureSizes(pieces)
    val locales = LocalLocaleList.current
    val measurer = remember(resolver, density, direction, locales) {
        TextMeasurer(
            defaultFontFamilyResolver = resolver,
            defaultDensity = density,
            defaultLayoutDirection = direction,
            defaultLocaleList = locales,
            cacheSize = 0,
        )
    }
    val turn by rememberUpdatedState(onTurn)
    val from by rememberUpdatedState(part)
    val live = remember(snapshot) {
        movableContentOf<PageSet?, Int> { set, page ->
            Box(
                Modifier.fillMaxSize().drawWithContent {
                    snapshot.record { this@drawWithContent.drawContent() }
                    drawLayer(snapshot)
                },
            ) {
                Sheet {
                    if (set == null) {
                        Text(stringResource(R.string.story_loading_chapter), color = muted)
                    } else {
                        PageView(set, page)
                    }
                }
            }
        }
    }

    BoxWithConstraints(
        modifier
            .fillMaxSize()
            .clipToBounds()
            .pointerInput(Unit) {
                val far = SWIPE_DISTANCE.dp.toPx()
                val fast = SWIPE_SPEED.dp.toPx()

                awaitEachGesture {
                    val down = awaitFirstDown(requireUnconsumed = false, pass = PointerEventPass.Initial)
                    var last = down

                    if (down.type == PointerType.Mouse) {
                        return@awaitEachGesture
                    }

                    while (last.pressed) {
                        last = awaitPointerEvent(PointerEventPass.Initial).changes.firstOrNull { it.id == down.id } ?: return@awaitEachGesture
                    }

                    val across = last.position.x - down.position.x
                    val along = last.position.y - down.position.y
                    val took = maxOf(1L, last.uptimeMillis - down.uptimeMillis)

                    if (abs(across) >= far && abs(across) > abs(along) && abs(across) / took >= fast) {
                        turn(if (across < 0) 1 else -1)
                    }
                }
            },
    ) {
        val widest = with(density) { constraints.maxWidth - (paperStart + paperEnd).roundToPx() }
        val width = if (lineWidth == null) widest else minOf(widest, with(density) { lineWidth.roundToPx() })
        val height = with(density) { constraints.maxHeight - (paperTop + paperBottom).roundToPx() }
        val known = sizes.toMap()

        LaunchedEffect(pieces, look, width, height, known) {
            if (pieces != null && width > 0 && height > 0) {
                pager.use(setPages(pieces, look, width, height, known, measurer), from)
            }
        }

        val turning = pager.turning
        val set = pager.set

        if (turning == null) {
            live(set, pager.shown)
        } else {
            val old: @Composable () -> Unit = {
                if (turning.image != null) {
                    Image(turning.image, null, Modifier.fillMaxSize(), contentScale = ContentScale.FillBounds)
                } else {
                    Sheet {
                        if (set != null && turning.from != null) {
                            PageView(set, turning.from)
                        }
                    }
                }
            }

            if (turning.forward) {
                live(set, pager.shown)
            } else {
                old()
            }

            Leaf(pager, turning.forward) {
                if (turning.forward) {
                    old()
                } else {
                    live(set, pager.shown)
                }
            }
        }
    }
}
