package app.plof.game.core.ui

import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.scale
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.foundation.clickable
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.TextUnit
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof

/** Sfondo a feltro: tinta con luce al centro e un leggero intreccio di puntini. */
@Composable
fun FeltBackground(modifier: Modifier = Modifier, content: @Composable BoxScope.() -> Unit) {
    Box(
        modifier
            .fillMaxSize()
            .drawBehind {
                drawRect(
                    Brush.radialGradient(
                        listOf(Plof.FeltLight, Plof.Felt, Plof.FeltDark, Plof.FeltDeep),
                        center = Offset(size.width / 2, size.height * 0.35f),
                        radius = size.maxDimension * 0.85f,
                    ),
                )
                // trama del feltro
                val step = 9.dp.toPx()
                val dot = 0.9.dp.toPx()
                var y = 0f
                var odd = false
                while (y < size.height) {
                    var x = if (odd) step / 2 else 0f
                    while (x < size.width) {
                        drawCircle(Color.Black.copy(alpha = 0.06f), dot, Offset(x, y))
                        x += step
                    }
                    y += step
                    odd = !odd
                }
            },
        content = content,
    )
}

/** La scritta "plof!" con il punto esclamativo rubino o oro. */
@Composable
fun Wordmark(size: TextUnit = 64.sp, bang: Color = Plof.Gold, modifier: Modifier = Modifier) {
    Text(
        buildAnnotatedString {
            withStyle(SpanStyle(color = Plof.Cream)) { append("plof") }
            withStyle(SpanStyle(color = bang)) { append("!") }
        },
        modifier = modifier,
        fontFamily = Fredoka,
        fontWeight = FontWeight.Bold,
        fontSize = size,
    )
}

/**
 * Una tessera disegnata: faccia color crema con luce dall'alto, bordo più scuro sotto per
 * lo spessore, lettera grande e valore in piccolo in basso a destra (spec §7.6).
 */
@Composable
fun Tile(
    letter: String,
    value: Int?,
    size: Dp,
    modifier: Modifier = Modifier,
    glow: Color? = null,
    auto: Boolean = false, // posata da sola allo scadere del tempo: un po' più scura
    skin: TileSkin = LocalLook.current.tile,
) {
    val face = if (auto) shade(skin.face) else skin.face
    val radius = size * 0.2f
    val depth = size * 0.07f
    Box(
        modifier
            .size(size)
            .drawBehind {
                val r = CornerRadius(radius.toPx())
                val d = depth.toPx()
                glow?.let {
                    drawRoundRect(it.copy(alpha = 0.55f), Offset(-6.dp.toPx(), -6.dp.toPx()),
                        Size(this.size.width + 12.dp.toPx(), this.size.height + 12.dp.toPx()), CornerRadius(radius.toPx() + 6.dp.toPx()))
                }
                // ombra sul feltro
                drawRoundRect(Color.Black.copy(alpha = 0.28f), Offset(0f, d * 1.6f), this.size, r)
                // spessore
                drawRoundRect(skin.edge, Offset(0f, d), this.size, r)
                // faccia
                drawRoundRect(
                    Brush.verticalGradient(listOf(lighten(face), face, shade(face))),
                    Offset.Zero, Size(this.size.width, this.size.height - d * 0.2f), r,
                )
                // riflesso in alto
                drawRoundRect(
                    Color.White.copy(alpha = 0.35f),
                    Offset(this.size.width * 0.12f, this.size.height * 0.07f),
                    Size(this.size.width * 0.76f, this.size.height * 0.12f),
                    CornerRadius(this.size.height * 0.06f),
                )
            },
        contentAlignment = Alignment.Center,
    ) {
        val text = if (letter == "QU") "Qu" else letter
        Text(
            text,
            color = skin.ink,
            fontFamily = Fredoka,
            fontWeight = FontWeight.Bold,
            fontSize = (size.value * if (text.length > 1) 0.42f else 0.55f).sp,
            textAlign = TextAlign.Center,
            modifier = Modifier.padding(bottom = depth),
        )
        if (value != null) {
            Text(
                value.toString(),
                color = skin.ink.copy(alpha = 0.7f),
                fontFamily = Fredoka,
                fontWeight = FontWeight.SemiBold,
                fontSize = (size.value * 0.17f).sp,
                modifier = Modifier
                    .align(Alignment.BottomEnd)
                    .padding(end = size * 0.1f, bottom = size * 0.1f),
            )
        }
    }
}

private fun lighten(c: Color) = Color(
    red = c.red + (1 - c.red) * 0.45f, green = c.green + (1 - c.green) * 0.45f, blue = c.blue + (1 - c.blue) * 0.45f, alpha = c.alpha,
)

private fun shade(c: Color) = Color(red = c.red * 0.93f, green = c.green * 0.9f, blue = c.blue * 0.82f, alpha = c.alpha)

/** Pulsante grande e morbido: si schiaccia sotto il dito e torna su con un piccolo rimbalzo. */
@Composable
fun PlofButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    subtitle: String? = null,
    color: Color = Plof.Ruby,
    edge: Color = Plof.RubyDark,
    textColor: Color = Color.White,
    enabled: Boolean = true,
) {
    val source = remember { MutableInteractionSource() }
    val pressed by source.collectIsPressedAsState()
    val sounds = app.plof.game.core.audio.LocalSounds.current
    val scale by animateFloatAsState(
        if (pressed) 0.95f else 1f, spring(Spring.DampingRatioMediumBouncy, Spring.StiffnessMedium), label = "press",
    )
    val shape = RoundedCornerShape(22.dp)
    Box(
        modifier
            .scale(scale)
            .graphicsLayer { alpha = if (enabled) 1f else 0.5f }
            .drawBehind {
                val r = CornerRadius(22.dp.toPx())
                val d = if (pressed) 2.dp.toPx() else 6.dp.toPx()
                drawRoundRect(Color.Black.copy(alpha = 0.25f), Offset(0f, d + 3.dp.toPx()), size, r)
                drawRoundRect(edge, Offset(0f, d), size, r)
            }
            .clip(shape)
            .background(Brush.verticalGradient(listOf(lightenSoft(color), color)))
            .clickable(source, indication = null, enabled = enabled) {
                sounds.play(app.plof.game.core.audio.Sfx.Tap)
                onClick()
            }
            .heightIn(min = 64.dp)
            .fillMaxWidth()
            .padding(horizontal = 24.dp, vertical = 12.dp),
        contentAlignment = Alignment.Center,
    ) {
        Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center) {
            Text(text, color = textColor, style = MaterialTheme.typography.titleLarge)
            if (subtitle != null) {
                Text(subtitle, color = textColor.copy(alpha = 0.85f), style = MaterialTheme.typography.labelMedium, textAlign = TextAlign.Center)
            }
        }
    }
}

private fun lightenSoft(c: Color) = Color(
    red = c.red + (1 - c.red) * 0.18f, green = c.green + (1 - c.green) * 0.18f, blue = c.blue + (1 - c.blue) * 0.18f, alpha = c.alpha,
)

/** Barra del tempo arrotondata che si svuota; diventa rossa sotto il 25%. */
@Composable
fun TimeBar(fraction: Float, modifier: Modifier = Modifier, color: Color = Plof.Gold) {
    Canvas(modifier) {
        val r = CornerRadius(size.height / 2)
        drawRoundRect(Color.Black.copy(alpha = 0.3f), cornerRadius = r)
        val f = fraction.coerceIn(0f, 1f)
        if (f > 0f) {
            drawRoundRect(
                if (f < 0.25f) Plof.Invalid else color,
                size = Size(maxOf(size.height, size.width * f), size.height),
                cornerRadius = r,
            )
        }
    }
}
