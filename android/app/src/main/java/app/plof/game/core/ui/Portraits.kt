package app.plof.game.core.ui

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.rotate
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.ui.unit.Dp
import app.plof.game.core.ui.theme.Plof

/*
 * Ritratti disegnati in codice: avatar dei giocatori (gratuiti e del negozio) e personaggi del
 * computer. Ogni figura è fatta di forme semplici su una griglia 100×100, così resta nitida a
 * ogni dimensione e non pesa nulla.
 */

/** Ritratto rotondo con l'eventuale cornice. [id]: avatar ("avatar-03", "avatar-fox") o bot ("pip"). */
@Composable
fun Portrait(id: String?, size: Dp, modifier: Modifier = Modifier, frame: String? = null, dim: Boolean = false) {
    val ring = frameColors(frame)
    Box(modifier.size(size), contentAlignment = Alignment.Center) {
        val inner = if (ring != null) size * 0.86f else size
        Canvas(Modifier.size(inner).clip(CircleShape)) {
            drawPortrait(id ?: "avatar-01")
            if (dim) drawRect(Color.Black.copy(alpha = 0.55f))
        }
        if (ring != null) {
            Canvas(Modifier.size(size)) {
                val w = this.size.minDimension * 0.07f
                drawCircle(Brush.sweepGradient(ring), radius = this.size.minDimension / 2 - w / 2, style = Stroke(w))
                if (frame == "frame-daily-champion") star(Offset(this.size.width / 2, this.size.height - w * 0.6f), w * 1.3f, Plof.Gold)
            }
        }
    }
}

private fun frameColors(frame: String?): List<Color>? = when (frame) {
    "frame-silver" -> listOf(Color(0xFFE8ECF2), Color(0xFF9AA3B2), Color(0xFFF7F9FC), Color(0xFF8A93A3), Color(0xFFE8ECF2))
    "frame-gold" -> listOf(Color(0xFFFFE28A), Color(0xFFC8921C), Color(0xFFFFF1B8), Color(0xFFB57F12), Color(0xFFFFE28A))
    "frame-level-25" -> listOf(Color(0xFF3DDC84), Color(0xFF0E7A4B), Color(0xFFB8F5D3), Color(0xFF0E7A4B), Color(0xFF3DDC84))
    "frame-daily-champion" -> listOf(Color(0xFFB673F8), Color(0xFFFFD166), Color(0xFFE5384F), Color(0xFFFFD166), Color(0xFFB673F8))
    else -> null
}

/** I personaggi del computer hanno lo stesso aspetto in italiano e in inglese. */
fun botPortrait(botId: String): String = when (botId) {
    "pino", "pip" -> "bot-chick"
    "nonna-rina", "granny-rose" -> "bot-granny"
    "dottor-quark", "doctor-quark" -> "bot-scientist"
    "vera-scaccomatto", "vera-checkmate" -> "bot-chess"
    "capitan-lessico", "captain-lexicon" -> "bot-pirate"
    "professore", "professor" -> "bot-professor"
    else -> "bot-chick"
}

/** Avatar scelti nel profilo: i gratuiti più quelli del negozio. */
val FreeAvatars = (1..8).map { "avatar-%02d".format(it) }

private val Ink = Color(0xFF1B1A2E)
private val Skin = Color(0xFFF6CBA4)
private val Blush = Color(0xFFFF8FA3)

private class G(val s: DrawScope) {
    val u = s.size.minDimension / 100f
    fun p(x: Float, y: Float) = Offset(x * u, y * u)
    fun circle(c: Color, x: Float, y: Float, r: Float) = s.drawCircle(c, r * u, p(x, y))
    fun ring(c: Color, x: Float, y: Float, r: Float, w: Float) = s.drawCircle(c, r * u, p(x, y), style = Stroke(w * u))
    fun oval(c: Color, x: Float, y: Float, w: Float, h: Float) = s.drawOval(c, p(x - w / 2, y - h / 2), Size(w * u, h * u))
    fun rect(c: Color, x: Float, y: Float, w: Float, h: Float, r: Float = 0f) =
        s.drawRoundRect(c, p(x, y), Size(w * u, h * u), CornerRadius(r * u))
    fun poly(c: Color, vararg pts: Float) {
        val path = Path()
        path.moveTo(pts[0] * u, pts[1] * u)
        var i = 2
        while (i < pts.size) { path.lineTo(pts[i] * u, pts[i + 1] * u); i += 2 }
        path.close()
        s.drawPath(path, c)
    }
    fun line(c: Color, x1: Float, y1: Float, x2: Float, y2: Float, w: Float) =
        s.drawLine(c, p(x1, y1), p(x2, y2), w * u, StrokeCap.Round)
    fun arc(c: Color, x: Float, y: Float, w: Float, h: Float, start: Float, sweep: Float, sw: Float) =
        s.drawArc(c, start, sweep, false, p(x - w / 2, y - h / 2), Size(w * u, h * u), style = Stroke(sw * u, cap = StrokeCap.Round))
    fun bg(top: Color, bottom: Color) = s.drawRect(Brush.verticalGradient(listOf(top, bottom)))

    // tratti ricorrenti
    fun eyes(y: Float, dx: Float = 11f, r: Float = 4f, x: Float = 50f) {
        circle(Ink, x - dx, y, r); circle(Ink, x + dx, y, r)
        circle(Color.White, x - dx + r * 0.35f, y - r * 0.35f, r * 0.35f); circle(Color.White, x + dx + r * 0.35f, y - r * 0.35f, r * 0.35f)
    }
    fun smile(y: Float, w: Float = 14f, x: Float = 50f) = arc(Ink, x, y, w, w * 0.7f, 20f, 140f, 2.6f)
    fun cheeks(y: Float, dx: Float = 19f) {
        oval(Blush.copy(alpha = 0.55f), 50 - dx, y, 9f, 5f); oval(Blush.copy(alpha = 0.55f), 50 + dx, y, 9f, 5f)
    }
    fun shoulders(c: Color) = oval(c, 50f, 104f, 84f, 44f)
}

private fun DrawScope.drawPortrait(id: String) {
    val g = G(this)
    when (id) {
        "avatar-01" -> cat(g)
        "avatar-02" -> frog(g)
        "avatar-03" -> bear(g)
        "avatar-04" -> panda(g)
        "avatar-05" -> bunny(g)
        "avatar-06" -> robot(g)
        "avatar-07" -> penguin(g)
        "avatar-08" -> octopus(g)
        "avatar-fox" -> fox(g)
        "avatar-owl" -> owl(g)
        "avatar-letter-z" -> letterZ(g)
        "avatar-astronaut" -> astronaut(g)
        "avatar-level-5" -> starKid(g)
        "avatar-level-40" -> dragon(g)
        "avatar-wordsmith" -> wordsmith(g)
        "bot-chick" -> chick(g)
        "bot-granny" -> granny(g)
        "bot-scientist" -> scientist(g)
        "bot-chess" -> chess(g)
        "bot-pirate" -> pirate(g)
        "bot-professor" -> professor(g)
        else -> if (id.startsWith("bot-")) chick(g) else cat(g)
    }
}

// ------------------------------------------------------------------ avatar gratuiti

private fun cat(g: G) = with(g) {
    val fur = Color(0xFFF2A541); val inner = Color(0xFFFFC2A8)
    bg(Color(0xFF8CC8F0), Color(0xFF5E9FD8))
    shoulders(fur)
    poly(fur, 22f, 20f, 20f, 52f, 44f, 36f); poly(fur, 78f, 20f, 80f, 52f, 56f, 36f)
    poly(inner, 26f, 28f, 25f, 46f, 39f, 37f); poly(inner, 74f, 28f, 75f, 46f, 61f, 37f)
    circle(fur, 50f, 56f, 30f)
    oval(Color(0xFFFFE3C2), 50f, 68f, 30f, 18f)
    eyes(53f, 12f, 4.5f)
    poly(Color(0xFFE5677A), 46f, 62f, 54f, 62f, 50f, 66f)
    arc(Ink, 46f, 68f, 8f, 6f, 10f, 160f, 2f); arc(Ink, 54f, 68f, 8f, 6f, 10f, 160f, 2f)
    line(Ink.copy(alpha = 0.5f), 28f, 64f, 16f, 62f, 1.2f); line(Ink.copy(alpha = 0.5f), 72f, 64f, 84f, 62f, 1.2f)
    line(Ink.copy(alpha = 0.5f), 28f, 68f, 17f, 70f, 1.2f); line(Ink.copy(alpha = 0.5f), 72f, 68f, 83f, 70f, 1.2f)
}

private fun frog(g: G) = with(g) {
    val green = Color(0xFF63C46A); val dark = Color(0xFF3E9A4B)
    bg(Color(0xFFFAD4E2), Color(0xFFF4A7C3))
    shoulders(dark)
    oval(green, 50f, 62f, 72f, 50f)
    circle(green, 33f, 38f, 13f); circle(green, 67f, 38f, 13f)
    circle(Color.White, 33f, 38f, 9f); circle(Color.White, 67f, 38f, 9f)
    circle(Ink, 34f, 39f, 4.5f); circle(Ink, 66f, 39f, 4.5f)
    circle(Color.White, 35.5f, 37.5f, 1.5f); circle(Color.White, 67.5f, 37.5f, 1.5f)
    arc(Ink, 50f, 62f, 38f, 22f, 15f, 150f, 2.8f)
    cheeks(66f, 24f)
    circle(dark, 46f, 54f, 1.2f); circle(dark, 54f, 54f, 1.2f)
}

private fun bear(g: G) = with(g) {
    val fur = Color(0xFFA9744F); val light = Color(0xFFE6C29B)
    bg(Color(0xFFB8EBD5), Color(0xFF7FD3B0))
    shoulders(fur)
    circle(fur, 27f, 32f, 11f); circle(fur, 73f, 32f, 11f)
    circle(light, 27f, 32f, 6f); circle(light, 73f, 32f, 6f)
    circle(fur, 50f, 57f, 30f)
    oval(light, 50f, 68f, 24f, 18f)
    oval(Ink, 50f, 63f, 9f, 6f)
    eyes(52f, 12f, 4f)
    arc(Ink, 50f, 70f, 10f, 6f, 20f, 140f, 2.2f)
}

private fun panda(g: G) = with(g) {
    bg(Color(0xFFFFDDB0), Color(0xFFF7B977))
    shoulders(Ink)
    circle(Ink, 27f, 31f, 11f); circle(Ink, 73f, 31f, 11f)
    circle(Color.White, 50f, 57f, 30f)
    s.rotate(-20f, p(38f, 54f)) { oval(Ink, 38f, 54f, 15f, 19f) }
    s.rotate(20f, p(62f, 54f)) { oval(Ink, 62f, 54f, 15f, 19f) }
    circle(Color.White, 39f, 53f, 3.5f); circle(Color.White, 61f, 53f, 3.5f)
    circle(Ink, 39.5f, 53.5f, 2f); circle(Ink, 60.5f, 53.5f, 2f)
    oval(Ink, 50f, 66f, 8f, 5f)
    arc(Ink, 50f, 72f, 9f, 5f, 20f, 140f, 2f)
    cheeks(66f, 20f)
}

private fun bunny(g: G) = with(g) {
    val fur = Color(0xFFFFFBF5); val pink = Color(0xFFFFB3C6)
    bg(Color(0xFFC2B6F5), Color(0xFF9585E6))
    shoulders(fur)
    oval(fur, 37f, 24f, 14f, 40f); oval(fur, 63f, 24f, 14f, 40f)
    oval(pink, 37f, 25f, 7f, 30f); oval(pink, 63f, 25f, 7f, 30f)
    circle(fur, 50f, 60f, 27f)
    eyes(56f, 11f, 4f)
    poly(Color(0xFFE5677A), 47f, 63f, 53f, 63f, 50f, 66f)
    rect(Color.White, 47f, 67f, 6f, 6f, 1f)
    line(Ink.copy(alpha = 0.4f), 50f, 67f, 50f, 73f, 0.8f)
    cheeks(65f, 18f)
}

private fun robot(g: G) = with(g) {
    val metal = Color(0xFF8FA9C9); val darkM = Color(0xFF5D7699)
    bg(Color(0xFFFFE59A), Color(0xFFF7C948))
    shoulders(darkM)
    line(darkM, 50f, 30f, 50f, 18f, 2.5f); circle(Plof.Ruby, 50f, 16f, 5f)
    rect(metal, 22f, 30f, 56f, 50f, 12f)
    rect(darkM, 15f, 48f, 8f, 16f, 3f); rect(darkM, 77f, 48f, 8f, 16f, 3f)
    rect(Color(0xFF1E2B3F), 30f, 40f, 40f, 18f, 8f)
    circle(Color(0xFF5CF2FF), 41f, 49f, 4.5f); circle(Color(0xFF5CF2FF), 59f, 49f, 4.5f)
    for (i in 0..3) rect(darkM, 36f + i * 8f, 65f, 5f, 8f, 1.5f)
}

private fun penguin(g: G) = with(g) {
    val navy = Color(0xFF26324F)
    bg(Color(0xFFA9DDF6), Color(0xFF6CC1EC))
    shoulders(navy)
    circle(navy, 50f, 55f, 32f)
    circle(Color.White, 40f, 60f, 15f); circle(Color.White, 60f, 60f, 15f); oval(Color.White, 50f, 70f, 34f, 20f)
    eyes(55f, 10f, 3.8f)
    poly(Color(0xFFFF9F1C), 44f, 63f, 56f, 63f, 50f, 71f)
    cheeks(66f, 17f)
}

private fun octopus(g: G) = with(g) {
    val purple = Color(0xFF9B6BD6); val dark = Color(0xFF7A4DB8)
    bg(Color(0xFFFFD0B5), Color(0xFFFFA77A))
    for (i in 0..5) circle(dark, 22f + i * 11.2f, 84f, 8f)
    oval(purple, 50f, 52f, 60f, 62f)
    circle(dark.copy(alpha = 0.5f), 36f, 34f, 3f); circle(dark.copy(alpha = 0.5f), 64f, 30f, 2.5f); circle(dark.copy(alpha = 0.5f), 58f, 40f, 2f)
    circle(Color.White, 40f, 56f, 8f); circle(Color.White, 60f, 56f, 8f)
    circle(Ink, 41f, 57f, 4.5f); circle(Ink, 59f, 57f, 4.5f)
    circle(Color.White, 42.5f, 55.5f, 1.6f); circle(Color.White, 60.5f, 55.5f, 1.6f)
    smile(70f, 12f)
    cheeks(67f, 21f)
}

// ------------------------------------------------------------------ avatar del negozio

private fun fox(g: G) = with(g) {
    val fur = Color(0xFFF07B2C); val dark = Color(0xFF3A2416)
    bg(Color(0xFF3F7D63), Color(0xFF285A47))
    shoulders(fur)
    poly(fur, 20f, 16f, 22f, 52f, 44f, 38f); poly(fur, 80f, 16f, 78f, 52f, 56f, 38f)
    poly(dark, 20f, 16f, 23f, 30f, 30f, 25f); poly(dark, 80f, 16f, 77f, 30f, 70f, 25f)
    circle(fur, 50f, 56f, 29f)
    poly(Color.White, 22f, 56f, 50f, 86f, 50f, 64f); poly(Color.White, 78f, 56f, 50f, 86f, 50f, 64f)
    oval(Color.White, 50f, 74f, 20f, 14f)
    oval(Ink, 50f, 70f, 8f, 5f)
    // occhi a mandorla, furbi
    oval(Ink, 39f, 54f, 8f, 5f); oval(Ink, 61f, 54f, 8f, 5f)
    circle(Color.White, 40.5f, 53f, 1.2f); circle(Color.White, 62.5f, 53f, 1.2f)
}

private fun owl(g: G) = with(g) {
    val brown = Color(0xFF8B5E3C); val light = Color(0xFFD9B48F)
    bg(Color(0xFF433B73), Color(0xFF2A2450))
    circle(Color(0xFFFFF3B0), 82f, 18f, 7f)
    shoulders(brown)
    poly(brown, 24f, 22f, 30f, 44f, 42f, 36f); poly(brown, 76f, 22f, 70f, 44f, 58f, 36f)
    oval(brown, 50f, 60f, 60f, 56f)
    oval(light, 50f, 74f, 34f, 24f)
    circle(Color.White, 38f, 52f, 11f); circle(Color.White, 62f, 52f, 11f)
    ring(Color(0xFFFFB627), 38f, 52f, 11f, 2.5f); ring(Color(0xFFFFB627), 62f, 52f, 11f, 2.5f)
    circle(Ink, 38f, 53f, 5f); circle(Ink, 62f, 53f, 5f)
    circle(Color.White, 39.5f, 51.5f, 1.6f); circle(Color.White, 63.5f, 51.5f, 1.6f)
    poly(Color(0xFFFFB627), 46f, 60f, 54f, 60f, 50f, 68f)
}

private fun letterZ(g: G) = with(g) {
    bg(Color(0xFFE5384F), Color(0xFFB0213A))
    rect(Color.Black.copy(alpha = 0.25f), 22f, 26f, 56f, 56f, 12f)
    rect(Plof.TileEdge, 22f, 22f, 56f, 56f, 12f)
    rect(Plof.Tile, 22f, 20f, 56f, 54f, 12f)
    line(Ink, 35f, 33f, 63f, 33f, 7f); line(Ink, 63f, 33f, 37f, 61f, 7f); line(Ink, 37f, 61f, 65f, 61f, 7f)
    circle(Plof.Gold, 80f, 18f, 3f); circle(Plof.Gold, 16f, 84f, 2.5f)
}

private fun astronaut(g: G) = with(g) {
    bg(Color(0xFF1C1A40), Color(0xFF0E0C26))
    for ((x, y) in listOf(14f to 16f, 84f to 22f, 20f to 80f, 88f to 70f, 70f to 10f)) circle(Color.White.copy(alpha = 0.8f), x, y, 1.3f)
    shoulders(Color(0xFFE9EDF3))
    circle(Color(0xFFE9EDF3), 50f, 52f, 31f)
    rect(Color(0xFFC7CED9), 46f, 16f, 8f, 8f, 2f)
    rect(Color(0xFF1F3A6E), 28f, 38f, 44f, 30f, 14f)
    rect(Color(0xFF2E5EA8), 28f, 38f, 44f, 15f, 14f)
    oval(Color.White.copy(alpha = 0.5f), 38f, 44f, 10f, 5f)
    circle(Plof.Ruby, 72f, 78f, 4f)
    circle(Plof.Gold, 28f, 78f, 3f)
}

// ------------------------------------------------------------------ avatar premio

private fun starKid(g: G) = with(g) {
    bg(Color(0xFF4B3F9E), Color(0xFF2B2270))
    for ((x, y) in listOf(16f to 20f, 84f to 16f, 86f to 76f, 12f to 70f)) circle(Color.White.copy(alpha = 0.7f), x, y, 1.4f)
    s.star(p(50f, 56f), 40 * u, Color(0xFFFFD43B))
    s.star(p(50f, 58f), 30 * u, Color(0xFFFFE57A))
    eyes(54f, 9f, 4f)
    smile(64f, 12f)
    cheeks(62f, 15f)
}

private fun dragon(g: G) = with(g) {
    val green = Color(0xFF3FAE6A); val belly = Color(0xFFF7E08A)
    bg(Color(0xFFFF9F68), Color(0xFFE5384F))
    shoulders(green)
    poly(Color(0xFFF2E6C9), 30f, 36f, 22f, 12f, 40f, 30f); poly(Color(0xFFF2E6C9), 70f, 36f, 78f, 12f, 60f, 30f)
    poly(green, 50f, 22f, 44f, 34f, 56f, 34f)
    oval(green, 50f, 56f, 58f, 52f)
    oval(belly, 50f, 72f, 34f, 22f)
    circle(Ink, 47f, 70f, 1.6f); circle(Ink, 53f, 70f, 1.6f)
    circle(Plof.Gold, 39f, 52f, 6f); circle(Plof.Gold, 61f, 52f, 6f)
    oval(Ink, 39f, 52f, 2.4f, 8f); oval(Ink, 61f, 52f, 2.4f, 8f)
    arc(Ink, 50f, 76f, 14f, 6f, 20f, 140f, 2.2f)
}

private fun wordsmith(g: G) = with(g) {
    bg(Color(0xFFF4E1B8), Color(0xFFE2C084))
    // libro aperto con il viso
    poly(Color(0xFF8C3B2E), 14f, 34f, 50f, 40f, 86f, 34f, 86f, 80f, 50f, 86f, 14f, 80f)
    poly(Color(0xFFFFFBEF), 18f, 36f, 49f, 42f, 49f, 82f, 18f, 76f)
    poly(Color(0xFFFFF5DC), 51f, 42f, 82f, 36f, 82f, 76f, 51f, 82f)
    for (i in 0..3) { line(Ink.copy(alpha = 0.2f), 22f, 64f + i * 4f, 45f, 68f + i * 4f, 1f); line(Ink.copy(alpha = 0.2f), 55f, 68f + i * 4f, 78f, 64f + i * 4f, 1f) }
    eyes(52f, 15f, 3.8f)
    smile(58f, 10f)
    // penna d'oca
    line(Color(0xFF3A2416), 70f, 30f, 82f, 10f, 1.8f)
    poly(Color(0xFFFFFFFF), 82f, 10f, 72f, 26f, 78f, 26f, 88f, 12f)
}

// ------------------------------------------------------------------ personaggi del computer

private fun chick(g: G) = with(g) {
    val yellow = Color(0xFFFFD43B)
    bg(Color(0xFF9AD8FF), Color(0xFF5FB8F2))
    oval(Color(0xFF7CC576), 50f, 100f, 120f, 30f)
    oval(yellow, 50f, 62f, 58f, 56f)
    oval(yellow, 46f, 30f, 6f, 12f); oval(yellow, 52f, 28f, 6f, 14f); oval(yellow, 58f, 31f, 5f, 10f)
    oval(Color(0xFFF7B500), 26f, 70f, 12f, 20f); oval(Color(0xFFF7B500), 74f, 70f, 12f, 20f)
    eyes(54f, 10f, 4.5f)
    poly(Color(0xFFFF8C1A), 43f, 62f, 57f, 62f, 50f, 71f)
    cheeks(64f, 17f)
}

private fun granny(g: G) = with(g) {
    val hair = Color(0xFFDADDE5); val hairShade = Color(0xFFB7BCC8)
    bg(Color(0xFFF7BFCF), Color(0xFFEB8FAB))
    shoulders(Color(0xFF7A5BC7))
    rect(Color.White, 44f, 80f, 12f, 10f, 3f)
    circle(hair, 50f, 26f, 11f)
    circle(hair, 50f, 50f, 30f)
    circle(Skin, 50f, 57f, 24f)
    arc(hairShade, 50f, 40f, 46f, 22f, 190f, 160f, 5f)
    ring(Ink, 40f, 56f, 6.5f, 2f); ring(Ink, 60f, 56f, 6.5f, 2f); line(Ink, 46.5f, 56f, 53.5f, 56f, 2f)
    circle(Ink, 40f, 56f, 2.4f); circle(Ink, 60f, 56f, 2.4f)
    smile(68f, 12f)
    cheeks(64f, 17f)
    circle(Color.White, 26f, 64f, 2.6f); circle(Color.White, 74f, 64f, 2.6f)
}

private fun scientist(g: G) = with(g) {
    val hair = Color(0xFFF4F4F4)
    bg(Color(0xFFA2E8CC), Color(0xFF5CC9A3))
    shoulders(Color.White)
    poly(Color(0xFF3E7CB1), 44f, 82f, 56f, 82f, 50f, 100f)
    for ((x, y) in listOf(26f to 40f, 32f to 28f, 44f to 22f, 56f to 22f, 68f to 28f, 74f to 40f, 22f to 52f, 78f to 52f)) circle(hair, x, y, 10f)
    circle(Skin, 50f, 56f, 25f)
    // occhialoni alzati sulla fronte
    rect(Color(0xFF6B4F3A), 26f, 37f, 48f, 5f, 2.5f)
    circle(Color(0xFF6B4F3A), 41f, 39f, 7f); circle(Color(0xFF6B4F3A), 59f, 39f, 7f)
    circle(Color(0xFF8FE3FF), 41f, 39f, 4.5f); circle(Color(0xFF8FE3FF), 59f, 39f, 4.5f)
    eyes(56f, 10f, 3.8f)
    oval(hair, 44f, 68f, 12f, 5f); oval(hair, 56f, 68f, 12f, 5f)
    arc(Ink, 50f, 72f, 8f, 5f, 20f, 140f, 2f)
}

private fun chess(g: G) = with(g) {
    val hair = Color(0xFF2A1E33)
    bg(Color(0xFF3B3A52), Color(0xFF22213A))
    for (i in 0..7) rect(if (i % 2 == 0) Color.White else Ink, 14f + i * 9f, 86f, 9f, 9f)
    shoulders(Color(0xFF8E2A44))
    oval(hair, 50f, 56f, 60f, 64f)
    circle(Skin, 50f, 56f, 23f)
    arc(hair, 50f, 40f, 48f, 26f, 180f, 180f, 9f)
    // corona da regina degli scacchi
    poly(Plof.Gold, 36f, 30f, 38f, 18f, 44f, 26f, 50f, 14f, 56f, 26f, 62f, 18f, 64f, 30f)
    circle(Plof.Ruby, 50f, 24f, 2f)
    // sguardo sicuro: occhi socchiusi
    line(Ink, 37f, 55f, 45f, 54f, 2.6f); line(Ink, 55f, 54f, 63f, 55f, 2.6f)
    line(Ink, 37f, 49f, 45f, 47f, 1.6f); line(Ink, 55f, 47f, 63f, 49f, 1.6f)
    arc(Color(0xFFC2185B), 50f, 66f, 10f, 5f, 20f, 140f, 3f)
}

private fun pirate(g: G) = with(g) {
    val beard = Color(0xFFB5542A)
    bg(Color(0xFF6AB7EE), Color(0xFF2F86C9))
    oval(Color(0xFF1E5A8C), 50f, 102f, 120f, 26f)
    shoulders(Color(0xFF2B2B3A))
    circle(Skin, 50f, 54f, 24f)
    oval(beard, 50f, 72f, 40f, 26f)
    circle(Skin, 50f, 58f, 13f)
    oval(beard, 44f, 64f, 12f, 5f); oval(beard, 56f, 64f, 12f, 5f)
    // cappello
    poly(Color(0xFF1B1A2E), 20f, 38f, 34f, 18f, 50f, 24f, 66f, 18f, 80f, 38f)
    rect(Plof.Gold, 24f, 35f, 52f, 3f, 1.5f)
    circle(Color.White, 50f, 28f, 3.5f)
    // benda
    line(Ink, 30f, 42f, 70f, 54f, 1.8f)
    oval(Ink, 60f, 51f, 11f, 9f)
    circle(Ink, 40f, 50f, 3.8f); circle(Color.White, 41.3f, 48.8f, 1.3f)
    arc(Ink, 50f, 66f, 10f, 5f, 20f, 140f, 2.2f)
}

private fun professor(g: G) = with(g) {
    val grey = Color(0xFFCFCFD6)
    bg(Color(0xFF8C79D6), Color(0xFF6352B0))
    shoulders(Color(0xFF3A3550))
    poly(Plof.Ruby, 40f, 84f, 50f, 88f, 40f, 93f); poly(Plof.Ruby, 60f, 84f, 50f, 88f, 60f, 93f)
    oval(grey, 27f, 58f, 10f, 16f); oval(grey, 73f, 58f, 10f, 16f)
    circle(Skin, 50f, 57f, 24f)
    // tocco accademico
    rect(Ink, 33f, 28f, 34f, 9f, 2f)
    poly(Ink, 18f, 28f, 50f, 16f, 82f, 28f, 50f, 38f)
    line(Plof.Gold, 50f, 26f, 76f, 30f, 1.6f); line(Plof.Gold, 76f, 30f, 77f, 44f, 1.6f); circle(Plof.Gold, 77f, 45f, 2.5f)
    ring(Ink, 41f, 55f, 6f, 1.8f); ring(Ink, 59f, 55f, 6f, 1.8f); line(Ink, 47f, 55f, 53f, 55f, 1.8f)
    circle(Ink, 41f, 55f, 2.2f); circle(Ink, 59f, 55f, 2.2f)
    oval(grey, 44f, 67f, 13f, 6f); oval(grey, 56f, 67f, 13f, 6f)
}

internal fun DrawScope.star(c: Offset, r: Float, color: Color) {
    val path = Path()
    for (i in 0 until 10) {
        val a = Math.toRadians((-90 + i * 36).toDouble())
        val rr = if (i % 2 == 0) r else r * 0.45f
        val x = c.x + (rr * Math.cos(a)).toFloat()
        val y = c.y + (rr * Math.sin(a)).toFloat()
        if (i == 0) path.moveTo(x, y) else path.lineTo(x, y)
    }
    path.close()
    drawPath(path, color)
}

/** Ritratto di un giocatore: il personaggio se è un bot, altrimenti il suo avatar. */
@Composable
fun PlayerPortrait(avatarId: String?, botId: String?, size: Dp, modifier: Modifier = Modifier, frame: String? = null) {
    Portrait(if (botId != null) botPortrait(botId) else avatarId, size, modifier, frame)
}
