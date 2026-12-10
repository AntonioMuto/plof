package app.plof.game.feature.shop

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.Diamond
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sfx
import app.plof.game.core.network.Catalog
import app.plof.game.core.network.PlofApi
import app.plof.game.core.network.ShopItem
import app.plof.game.core.ui.DefaultTile
import app.plof.game.core.ui.ErrorRetry
import app.plof.game.core.ui.Loading
import app.plof.game.core.ui.LocalLook
import app.plof.game.core.ui.LookStore
import app.plof.game.core.ui.PlofButton
import app.plof.game.core.ui.PlofScreen
import app.plof.game.core.ui.Portrait
import app.plof.game.core.ui.RubyPill
import app.plof.game.core.ui.Tile
import app.plof.game.core.ui.categoryHint
import app.plof.game.core.ui.categoryName
import app.plof.game.core.ui.code
import app.plof.game.core.ui.errorText
import app.plof.game.core.ui.itemName
import app.plof.game.core.ui.rarityColor
import app.plof.game.core.ui.rarityName
import app.plof.game.core.ui.tableColor
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof
import app.plof.game.core.ui.tileSkin
import app.plof.game.core.ui.trailColor
import app.plof.game.core.ui.unlockText
import app.plof.game.feature.home.untilText
import kotlinx.coroutines.launch

private val categories = listOf("avatar", "tile", "table", "trail", "drop", "effect", "frame")

/**
 * Negozio (spec §6.4): oggetti solo estetici, comprati con i rubini. In cima quelli in evidenza
 * della settimana (con gli sconti), poi le categorie. Toccando un oggetto si vede in grande e
 * si compra o si equipaggia.
 */
@Composable
fun ShopScreen(api: PlofApi, looks: LookStore, onBack: () -> Unit) {
    var catalog by remember { mutableStateOf<Catalog?>(null) }
    var equipped by remember { mutableStateOf<Map<String, String?>>(emptyMap()) }
    var error by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableStateOf(0) }
    var category by remember { mutableStateOf("avatar") }
    var open by remember { mutableStateOf<ShopItem?>(null) }
    LaunchedEffect(attempt) {
        error = null
        runCatching {
            val c = api.catalog()
            val inv = api.inventory()
            catalog = c
            equipped = inv.equipped
            looks.update(inv.equipped)
        }.onFailure { error = it.code() }
    }
    val c = catalog
    PlofScreen(stringResource(R.string.shop), onBack, actions = { if (c != null) RubyPill(c.rubies) }) {
        when {
            error != null && c == null -> ErrorRetry(error) { attempt++ }
            c == null -> Loading()
            else -> {
                val featured = c.items.filter { it.featured }
                val inCat = c.items.filter { it.category == category }
                    .sortedWith(compareBy<ShopItem>({ !it.owned }, { it.finalPrice ?: Long.MAX_VALUE }))
                LazyVerticalGrid(
                    GridCells.Fixed(2), Modifier.weight(1f),
                    horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    if (featured.isNotEmpty()) {
                        item(span = { GridItemSpan(2) }) {
                            Row(verticalAlignment = Alignment.Bottom) {
                                Text(stringResource(R.string.featured), color = Plof.Cream, style = MaterialTheme.typography.titleMedium, modifier = Modifier.weight(1f))
                                if (c.endsAt.isNotEmpty()) {
                                    Text(stringResource(R.string.renews_in, untilText(c.endsAt)), color = Plof.Cream.copy(alpha = 0.6f), style = MaterialTheme.typography.labelMedium)
                                }
                            }
                        }
                        item(span = { GridItemSpan(2) }) {
                            Row(Modifier.horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                                for (it in featured) ItemCard(it, equipped, Modifier.width(150.dp)) { open = it }
                            }
                        }
                    }
                    item(span = { GridItemSpan(2) }) {
                        Row(
                            Modifier.horizontalScroll(rememberScrollState()).padding(top = 8.dp),
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            val sounds = LocalSounds.current
                            for (cat in categories) {
                                val on = cat == category
                                Text(
                                    categoryName(cat), fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 15.sp,
                                    color = if (on) Plof.Ink else Plof.Cream,
                                    modifier = Modifier.clip(RoundedCornerShape(50))
                                        .background(if (on) Plof.Gold else Color.Black.copy(alpha = 0.25f))
                                        .clickable { sounds.play(Sfx.Tap); category = cat }
                                        .padding(horizontal = 14.dp, vertical = 8.dp),
                                )
                            }
                        }
                    }
                    item(span = { GridItemSpan(2) }) {
                        Text(categoryHint(category), color = Plof.Cream.copy(alpha = 0.65f), style = MaterialTheme.typography.bodySmall)
                    }
                    items(inCat, key = { it.id }) { ItemCard(it, equipped, Modifier) { open = it } }
                    item(span = { GridItemSpan(2) }) { Spacer(Modifier.height(16.dp)) }
                }
            }
        }
    }

    val item = open
    if (item != null && c != null) {
        ItemDialog(
            item, c.rubies, equipped[item.category] == item.id || (item.category == "avatar" && equipped["avatar"] == null && item.id == "avatar-01"),
            api,
            onBought = { p ->
                catalog = c.copy(rubies = p.rubies, items = c.items.map { if (it.id == p.itemId) it.copy(owned = true) else it })
                open = item.copy(owned = true)
            },
            onEquipped = { inv -> equipped = inv.equipped; looks.update(inv.equipped) },
            onClose = { open = null },
        )
    }
}

@Composable
private fun ItemCard(item: ShopItem, equipped: Map<String, String?>, modifier: Modifier, onClick: () -> Unit) {
    val sounds = LocalSounds.current
    val rc = rarityColor(item.rarity)
    val isOn = equipped[item.category] == item.id
    Column(
        modifier.clip(RoundedCornerShape(18.dp))
            .background(Brush.verticalGradient(listOf(rc.copy(alpha = 0.28f), Color.Black.copy(alpha = 0.25f))))
            .border(2.dp, if (isOn) Plof.Gold else rc.copy(alpha = 0.5f), RoundedCornerShape(18.dp))
            .clickable { sounds.play(Sfx.Tap); onClick() }
            .padding(10.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Box(Modifier.fillMaxWidth().aspectRatio(1.2f), contentAlignment = Alignment.Center) {
            ItemPreview(item.id, item.category, 92.dp)
            if (item.discount > 0 && !item.owned) {
                Text(
                    "-${item.discount}%", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 13.sp, color = Color.White,
                    modifier = Modifier.align(Alignment.TopEnd).clip(RoundedCornerShape(50)).background(Plof.Ruby).padding(horizontal = 7.dp, vertical = 2.dp),
                )
            }
        }
        Text(itemName(item.id), color = Plof.Cream, fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 16.sp, maxLines = 1, textAlign = TextAlign.Center)
        Text(rarityName(item.rarity), color = rc, style = MaterialTheme.typography.labelSmall)
        Spacer(Modifier.height(6.dp))
        PriceTag(item, isOn)
    }
}

@Composable
private fun PriceTag(item: ShopItem, equipped: Boolean) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        when {
            equipped -> {
                Icon(Icons.Rounded.CheckCircle, null, tint = Plof.Gold, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(4.dp))
                Text(stringResource(R.string.equipped), color = Plof.Gold, style = MaterialTheme.typography.labelLarge)
            }
            item.owned -> Text(stringResource(R.string.owned), color = Plof.Valid, style = MaterialTheme.typography.labelLarge)
            item.finalPrice == null -> {
                Icon(Icons.Rounded.Lock, null, tint = Plof.Cream.copy(alpha = 0.6f), modifier = Modifier.size(15.dp))
                Spacer(Modifier.width(4.dp))
                Text(stringResource(R.string.not_for_sale), color = Plof.Cream.copy(alpha = 0.6f), style = MaterialTheme.typography.labelLarge)
            }
            else -> {
                Icon(Icons.Rounded.Diamond, null, tint = Plof.Ruby, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(4.dp))
                if (item.discount > 0 && item.price != null) {
                    Text(
                        "${item.price}", color = Plof.Cream.copy(alpha = 0.5f), style = MaterialTheme.typography.labelMedium,
                        textDecoration = TextDecoration.LineThrough,
                    )
                    Spacer(Modifier.width(4.dp))
                }
                Text("${item.finalPrice}", color = Plof.Cream, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 16.sp)
            }
        }
    }
}

@Composable
private fun ItemDialog(
    item: ShopItem,
    rubies: Long,
    isEquipped: Boolean,
    api: PlofApi,
    onBought: (app.plof.game.core.network.Purchase) -> Unit,
    onEquipped: (app.plof.game.core.network.Inventory) -> Unit,
    onClose: () -> Unit,
) {
    val scope = rememberCoroutineScope()
    val sounds = LocalSounds.current
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var equippedNow by remember(item.id) { mutableStateOf(isEquipped) }
    AlertDialog(
        onDismissRequest = onClose,
        containerColor = Plof.FeltDark,
        title = {
            Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                ItemPreview(item.id, item.category, 150.dp)
                Spacer(Modifier.height(10.dp))
                Text(itemName(item.id), color = Plof.Cream, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 24.sp)
                Text("${rarityName(item.rarity)} · ${categoryName(item.category)}", color = rarityColor(item.rarity), style = MaterialTheme.typography.labelLarge)
            }
        },
        text = {
            Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                Text(categoryHint(item.category), color = Plof.Cream.copy(alpha = 0.8f), textAlign = TextAlign.Center, style = MaterialTheme.typography.bodyMedium)
                if (!item.owned && item.finalPrice == null) {
                    unlockText(item.unlock)?.let {
                        Spacer(Modifier.height(8.dp))
                        Text(it, color = Plof.Gold, textAlign = TextAlign.Center, style = MaterialTheme.typography.bodyMedium)
                    }
                }
                error?.let {
                    Spacer(Modifier.height(8.dp))
                    Text(errorText(it), color = Plof.Invalid, textAlign = TextAlign.Center, style = MaterialTheme.typography.bodyMedium)
                }
                Spacer(Modifier.height(14.dp))
                val price = item.finalPrice
                when {
                    item.owned && equippedNow -> PlofButton(stringResource(R.string.unequip), {
                        if (item.category == "avatar") return@PlofButton // un avatar c'è sempre: si cambia, non si toglie
                        busy = true
                        scope.launch {
                            runCatching { api.equip(item.category, "") }
                                .onSuccess { onEquipped(it); equippedNow = false }
                                .onFailure { error = it.code() }
                            busy = false
                        }
                    }, color = Plof.FeltLight, edge = Plof.FeltDeep, enabled = !busy && item.category != "avatar")
                    item.owned -> PlofButton(stringResource(R.string.equip), {
                        busy = true
                        scope.launch {
                            runCatching { api.equip(item.category, item.id) }
                                .onSuccess { onEquipped(it); equippedNow = true; sounds.play(Sfx.Valid) }
                                .onFailure { error = it.code() }
                            busy = false
                        }
                    }, color = Plof.Gold, edge = Plof.GoldDark, textColor = Plof.Ink, enabled = !busy)
                    price != null -> PlofButton(stringResource(R.string.buy_for, price), {
                        busy = true
                        scope.launch {
                            runCatching { api.buy(item.id) }
                                .onSuccess { onBought(it); sounds.play(Sfx.Result) }
                                .onFailure { error = it.code() }
                            busy = false
                        }
                    }, enabled = !busy && rubies >= price)
                }
                if (!item.owned && price != null && rubies < price) {
                    Spacer(Modifier.height(6.dp))
                    Text(stringResource(R.string.not_enough_rubies, price - rubies), color = Plof.Cream.copy(alpha = 0.7f), style = MaterialTheme.typography.labelMedium)
                }
            }
        },
        confirmButton = { TextButton(onClose) { Text(stringResource(R.string.close), color = Plof.Cream) } },
    )
}

/** Anteprima di un oggetto, disegnata come apparirà in gioco. */
@Composable
fun ItemPreview(id: String, category: String, size: Dp) {
    val look = LocalLook.current
    when (category) {
        "avatar" -> Portrait(id, size)
        "frame" -> Portrait(look.avatar, size, frame = id)
        "tile" -> Row(horizontalArrangement = Arrangement.spacedBy(size * 0.06f)) {
            val skin = tileSkin(id) ?: DefaultTile
            Tile("P", 3, size * 0.47f, skin = skin)
            Tile("F", 4, size * 0.47f, skin = skin)
        }
        "table", "trail" -> MiniBoard(
            table = if (category == "table") tableColor(id) ?: Plof.FeltDeep else look.table,
            trail = if (category == "trail") trailColor(id) else null,
            size = size,
        )
        "drop" -> Box(Modifier.size(size), contentAlignment = Alignment.Center) {
            Canvas(Modifier.size(size)) {
                val w = this.size.width
                // tracce del movimento sopra la tessera
                val c = if (id == "drop-feather") Plof.Cream.copy(alpha = 0.5f) else Plof.Gold.copy(alpha = 0.45f)
                for (i in 0..2) {
                    val x = w * (0.32f + i * 0.18f)
                    if (id == "drop-feather") {
                        val p = Path().apply { moveTo(x, w * 0.05f); quadraticTo(x + w * 0.08f, w * 0.15f, x, w * 0.25f) }
                        drawPath(p, c, style = Stroke(w * 0.025f, cap = StrokeCap.Round))
                    } else {
                        drawLine(c, Offset(x, w * 0.05f), Offset(x, w * 0.25f), w * 0.025f, StrokeCap.Round)
                    }
                }
            }
            Box(Modifier.padding(top = size * 0.3f)) {
                Tile("A", 1, size * 0.55f, modifier = Modifier.graphicsLayer { alpha = if (id == "drop-fade") 0.55f else 1f })
            }
        }
        "effect" -> Box(Modifier.size(size), contentAlignment = Alignment.Center) {
            val colors = when (id) {
                "fx-fireworks" -> listOf(Color(0xFFFF6A2B), Color(0xFF7FD6FF), Color(0xFFB673F8), Color.White)
                "fx-level-30" -> listOf(Plof.Gold, Color.White, Color(0xFFFFB627))
                else -> listOf(Plof.Gold, Plof.Ruby, Plof.Valid, Color(0xFF7FD6FF), Color(0xFFB673F8))
            }
            Canvas(Modifier.size(size)) {
                val w = this.size.width
                val rnd = java.util.Random(id.hashCode().toLong())
                repeat(26) { k ->
                    val a = rnd.nextDouble() * Math.PI * 2
                    val d = w * (0.22f + rnd.nextFloat() * 0.26f)
                    val o = Offset(w / 2 + (d * Math.cos(a)).toFloat(), w / 2 + (d * Math.sin(a)).toFloat())
                    val col = colors[k % colors.size]
                    if (id == "fx-confetti") drawRect(col, o, Size(w * 0.05f, w * 0.03f))
                    else drawCircle(col, w * 0.022f, o)
                }
            }
            Tile("W", 4, size * 0.42f)
        }
        else -> Text(itemName(id), color = Plof.Gold, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 18.sp)
    }
}

/** Piccolo tavolo con tre tessere e, se c'è, la scia del dito che le unisce. */
@Composable
private fun MiniBoard(table: Color, trail: Color?, size: Dp) {
    Box(Modifier.size(size).clip(RoundedCornerShape(size * 0.14f)).background(table), contentAlignment = Alignment.Center) {
        val cell = size * 0.27f
        Column(verticalArrangement = Arrangement.spacedBy(size * 0.04f)) {
            for (row in 0..2) Row(horizontalArrangement = Arrangement.spacedBy(size * 0.04f)) {
                for (col in 0..2) {
                    val letter = "PLOFAIRES"[row * 3 + col].toString()
                    Tile(letter, null, cell, glow = if (trail != null && (row == col)) trail else null)
                }
            }
        }
        if (trail != null) {
            Canvas(Modifier.fillMaxSize()) {
                val w = this.size.width
                val step = w * 0.31f
                val start = w * 0.19f
                val p = Path().apply { moveTo(start, start); lineTo(start + step, start + step); lineTo(start + 2 * step, start + 2 * step) }
                drawPath(p, trail.copy(alpha = 0.3f), style = Stroke(w * 0.09f, cap = StrokeCap.Round, join = StrokeJoin.Round))
                drawPath(p, trail.copy(alpha = 0.8f), style = Stroke(w * 0.03f, cap = StrokeCap.Round, join = StrokeJoin.Round))
            }
        }
    }
}
