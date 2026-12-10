package app.plof.game.core.ui

import android.os.Build
import android.view.HapticFeedbackConstants
import android.view.View
import androidx.compose.foundation.Canvas
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.rotate
import androidx.compose.ui.geometry.Size
import kotlin.math.cos
import kotlin.math.sin
import kotlin.random.Random

/**
 * Sistema di particelle leggero: coriandoli, scintille e polvere. Le particelle vivono in una
 * lista normale; un contatore di fotogrammi fa ridisegnare solo il Canvas, senza ricomporre
 * il resto della schermata.
 */
@Stable
class Particles {
    private class P(
        var x: Float, var y: Float, var vx: Float, var vy: Float,
        var life: Float, val maxLife: Float, val size: Float, val color: Color,
        var angle: Float, val spin: Float, val gravity: Float, val square: Boolean,
    )

    private val list = ArrayList<P>()
    internal var frame by mutableLongStateOf(0L)
    internal val active get() = list.isNotEmpty()

    /** Esplosione di coriandoli e scintille (parola valida). */
    fun burst(at: Offset, count: Int, colors: List<Color>, speed: Float, sizePx: Float) {
        repeat(count) {
            val a = Random.nextFloat() * 6.2832f
            val v = speed * (0.35f + Random.nextFloat() * 0.75f)
            val life = 0.6f + Random.nextFloat() * 0.6f
            list += P(
                at.x, at.y, cos(a) * v, sin(a) * v - speed * 0.35f, life, life,
                sizePx * (0.5f + Random.nextFloat()), colors.random(),
                Random.nextFloat() * 360f, (Random.nextFloat() - 0.5f) * 720f, speed * 1.6f, Random.nextBoolean(),
            )
        }
        frame++
    }

    /** Sbuffo di polvere quando una tessera tocca il fondo. */
    fun dust(at: Offset, width: Float, sizePx: Float) {
        repeat(8) {
            val dir = if (it % 2 == 0) -1f else 1f
            val life = 0.35f + Random.nextFloat() * 0.25f
            list += P(
                at.x + dir * Random.nextFloat() * width * 0.4f, at.y,
                dir * (60f + Random.nextFloat() * 140f), -(20f + Random.nextFloat() * 60f), life, life,
                sizePx * (0.6f + Random.nextFloat() * 0.8f), Color(0xFFFFF4DC).copy(alpha = 0.7f),
                0f, 0f, 120f, false,
            )
        }
        frame++
    }

    internal fun step(dt: Float) {
        val it = list.iterator()
        while (it.hasNext()) {
            val p = it.next()
            p.life -= dt
            if (p.life <= 0f) { it.remove(); continue }
            p.vy += p.gravity * dt
            p.vx *= 0.985f
            p.x += p.vx * dt
            p.y += p.vy * dt
            p.angle += p.spin * dt
        }
        frame++
    }

    internal fun draw(scope: androidx.compose.ui.graphics.drawscope.DrawScope) = with(scope) {
        for (p in list) {
            val alpha = (p.life / p.maxLife).coerceIn(0f, 1f)
            val c = p.color.copy(alpha = p.color.alpha * alpha)
            if (p.square) {
                rotate(p.angle, Offset(p.x, p.y)) {
                    drawRect(c, Offset(p.x - p.size / 2, p.y - p.size / 3), Size(p.size, p.size * 0.66f))
                }
            } else {
                drawCircle(c, p.size / 2, Offset(p.x, p.y))
            }
        }
    }
}

@Composable
fun rememberParticles() = remember { Particles() }

/** Livello che disegna le particelle; gira solo finché ce n'è qualcuna. */
@Composable
fun ParticleLayer(particles: Particles, modifier: Modifier = Modifier) {
    val active = particles.frame >= 0 && particles.active
    LaunchedEffect(active) {
        if (!active) return@LaunchedEffect
        var last = 0L
        while (particles.active) {
            withFrameNanos { now ->
                val dt = if (last == 0L) 0.016f else ((now - last) / 1e9f).coerceAtMost(0.05f)
                last = now
                particles.step(dt)
            }
        }
    }
    Canvas(modifier) {
        particles.frame // ridisegna a ogni fotogramma
        particles.draw(this)
    }
}

/** Vibrazioni brevi, con le costanti più ricche dove il sistema le offre. */
class Haptics(private val view: View) {
    fun tick() = view.performHapticFeedback(HapticFeedbackConstants.CLOCK_TICK)
    fun drop() = view.performHapticFeedback(HapticFeedbackConstants.KEYBOARD_TAP)
    fun confirm() = view.performHapticFeedback(
        if (Build.VERSION.SDK_INT >= 30) HapticFeedbackConstants.CONFIRM else HapticFeedbackConstants.VIRTUAL_KEY,
    )
    fun reject() = view.performHapticFeedback(
        if (Build.VERSION.SDK_INT >= 30) HapticFeedbackConstants.REJECT else HapticFeedbackConstants.LONG_PRESS,
    )
    fun big() = view.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS)
}
