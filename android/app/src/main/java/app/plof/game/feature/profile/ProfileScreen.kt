package app.plof.game.feature.profile

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.EmojiEvents
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sfx
import app.plof.game.core.network.Inventory
import app.plof.game.core.network.PlofApi
import app.plof.game.core.network.ProfileDto
import app.plof.game.core.network.ProgressDto
import app.plof.game.core.network.Stats
import app.plof.game.core.ui.ErrorRetry
import app.plof.game.core.ui.FreeAvatars
import app.plof.game.core.ui.Loading
import app.plof.game.core.ui.LookStore
import app.plof.game.core.ui.Panel
import app.plof.game.core.ui.PlofScreen
import app.plof.game.core.ui.Portrait
import app.plof.game.core.ui.SectionTitle
import app.plof.game.core.ui.Segmented
import app.plof.game.core.ui.TierChip
import app.plof.game.core.ui.achievementName
import app.plof.game.core.ui.code
import app.plof.game.core.ui.itemName
import app.plof.game.core.ui.ordinal
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof
import kotlinx.coroutines.launch
import kotlin.math.roundToInt

/** Profilo del giocatore (spec §8): aspetto, livello, statistiche, classifiche, obiettivi. */
@Composable
fun ProfileScreen(api: PlofApi, looks: LookStore, onBack: () -> Unit, onShop: () -> Unit) {
    var profile by remember { mutableStateOf<ProfileDto?>(null) }
    var progress by remember { mutableStateOf<ProgressDto?>(null) }
    var inventory by remember { mutableStateOf<Inventory?>(null) }
    var error by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableStateOf(0) }
    var picker by remember { mutableStateOf<String?>(null) } // slot da scegliere: avatar, frame, title
    LaunchedEffect(attempt) {
        error = null
        runCatching {
            val me = api.me()
            launch { runCatching { api.progress() }.onSuccess { progress = it } }
            launch { runCatching { api.inventory() }.onSuccess { inventory = it; looks.update(it.equipped) } }
            profile = api.profile(me.id)
        }.onFailure { error = it.code() }
    }
    val p = profile
    PlofScreen(stringResource(R.string.profile), onBack) {
        when {
            error != null && p == null -> ErrorRetry(error) { attempt++ }
            p == null -> Loading()
            else -> Column(Modifier.verticalScroll(rememberScrollState())) {
                val look = looks.look
                Header(p, progress, look.avatar, look.frame, look.title) { picker = it }
                Spacer(Modifier.height(10.dp))
                StatsPanel(p)
                RatingsPanel(p)
                DailyPanel(p)
                CollectionPanel(p, onShop)
                progress?.let { AchievementsPanel(it) }
                Spacer(Modifier.height(24.dp))
            }
        }
    }

    val slot = picker
    val inv = inventory
    if (slot != null) {
        val look = looks.look
        Picker(slot, inv, mapOf("avatar" to look.avatar, "frame" to look.frame, "title" to look.title)[slot], look.avatar, api,
            onPicked = { newInv ->
                inventory = newInv
                looks.update(newInv.equipped)
                profile = profile?.let { pr ->
                    pr.copy(avatarId = newInv.equipped["avatar"] ?: pr.avatarId, frameId = newInv.equipped["frame"], titleId = newInv.equipped["title"])
                }
            },
            onClose = { picker = null },
        )
    }
}

@Composable
private fun Header(p: ProfileDto, progress: ProgressDto?, avatar: String, frame: String?, title: String?, onPick: (String) -> Unit) {
    val sounds = LocalSounds.current
    Panel {
        Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
            Box(contentAlignment = Alignment.BottomEnd) {
                Portrait(avatar, 120.dp, frame = frame, modifier = Modifier.clip(CircleShape).clickable { sounds.play(Sfx.Tap); onPick("avatar") })
                Box(Modifier.size(34.dp).clip(CircleShape).background(Plof.Gold), contentAlignment = Alignment.Center) {
                    Icon(Icons.Rounded.Edit, stringResource(R.string.change_avatar), tint = Plof.Ink, modifier = Modifier.size(18.dp))
                }
            }
            Spacer(Modifier.height(10.dp))
            Text(p.nickname, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 26.sp, color = Plof.Cream)
            Text(
                title?.let { itemName(it) } ?: stringResource(R.string.no_title), color = if (title != null) Plof.Gold else Plof.Cream.copy(alpha = 0.5f),
                style = MaterialTheme.typography.labelLarge,
            )
            Spacer(Modifier.height(12.dp))
            val level = progress?.level ?: p.level
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Box(Modifier.size(42.dp).clip(CircleShape).background(Plof.Gold), contentAlignment = Alignment.Center) {
                    Text("$level", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 18.sp, color = Plof.Ink)
                }
                Spacer(Modifier.width(10.dp))
                Column(Modifier.weight(1f)) {
                    Text(stringResource(R.string.level_n, level), color = Plof.Cream, style = MaterialTheme.typography.titleMedium)
                    if (progress != null && progress.nextXp > progress.levelXp) {
                        val f = ((progress.xp - progress.levelXp).toFloat() / (progress.nextXp - progress.levelXp)).coerceIn(0f, 1f)
                        LinearProgressIndicator(
                            progress = { f }, color = Plof.Gold, trackColor = Color.Black.copy(alpha = 0.3f),
                            gapSize = 0.dp, drawStopIndicator = {},
                            modifier = Modifier.fillMaxWidth().height(8.dp).clip(RoundedCornerShape(50)),
                        )
                        Text(
                            stringResource(R.string.xp_to_next, progress.nextXp - progress.xp), color = Plof.Cream.copy(alpha = 0.65f),
                            style = MaterialTheme.typography.labelSmall, modifier = Modifier.padding(top = 2.dp),
                        )
                    }
                }
            }
            Spacer(Modifier.height(12.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                SmallButton(stringResource(R.string.change_avatar)) { onPick("avatar") }
                SmallButton(stringResource(R.string.cat_frame)) { onPick("frame") }
                SmallButton(stringResource(R.string.cat_title)) { onPick("title") }
            }
        }
    }
}

@Composable
private fun SmallButton(text: String, onClick: () -> Unit) {
    val sounds = LocalSounds.current
    Text(
        text, fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 14.sp, color = Plof.Cream,
        modifier = Modifier.clip(RoundedCornerShape(50)).background(Color.Black.copy(alpha = 0.3f))
            .clickable { sounds.play(Sfx.Tap); onClick() }.padding(horizontal = 14.dp, vertical = 8.dp),
    )
}

@Composable
private fun StatsPanel(p: ProfileDto) {
    var lang by remember { mutableStateOf("total") }
    SectionTitle(stringResource(R.string.stats))
    Segmented(
        listOf("total" to stringResource(R.string.stats_all), "it" to stringResource(R.string.lang_it), "en" to stringResource(R.string.lang_en)),
        lang, { lang = it },
    )
    Spacer(Modifier.height(8.dp))
    val s = p.stats[lang] ?: Stats()
    Panel {
        if (s.matches == 0 && s.bestRound == 0) {
            Text(stringResource(R.string.stats_empty), color = Plof.Cream.copy(alpha = 0.75f), style = MaterialTheme.typography.bodyMedium)
            return@Panel
        }
        StatGrid(
            listOf(
                stringResource(R.string.stat_matches) to "${s.matches}",
                stringResource(R.string.stat_wins) to "${s.wins}",
                stringResource(R.string.stat_win_rate) to "${(s.winRate * 100).roundToInt()}%",
                stringResource(R.string.stat_record) to "${s.wins}-${s.losses}-${s.draws}",
                stringResource(R.string.stat_best_round) to "${s.bestRound}",
                stringResource(R.string.stat_best_match) to "${s.bestMatch}",
                stringResource(R.string.stat_avg_words) to "%.1f".format(s.avgWords),
                stringResource(R.string.stat_avg_points) to "%.0f".format(s.avgPoints),
            ),
        )
        s.longestWord?.let { WordRecord(stringResource(R.string.stat_longest_word), it, null) }
        s.bestWord?.let { WordRecord(stringResource(R.string.stat_best_word), it, s.bestWordPoints) }
        p.favLetter?.let { WordRecord(stringResource(R.string.stat_fav_letter), it, null) }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun StatGrid(values: List<Pair<String, String>>) {
    FlowRow(Modifier.fillMaxWidth(), maxItemsInEachRow = 2, horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        for ((label, v) in values) {
            Column(
                Modifier.weight(1f).clip(RoundedCornerShape(14.dp)).background(Color.Black.copy(alpha = 0.22f)).padding(10.dp),
            ) {
                Text(v, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 22.sp, color = Plof.Gold)
                Text(label, color = Plof.Cream.copy(alpha = 0.75f), style = MaterialTheme.typography.labelMedium)
            }
        }
    }
}

@Composable
private fun WordRecord(label: String, word: String, points: Int?) {
    Row(Modifier.fillMaxWidth().padding(top = 10.dp), verticalAlignment = Alignment.CenterVertically) {
        Text(label, color = Plof.Cream.copy(alpha = 0.75f), style = MaterialTheme.typography.bodyMedium, modifier = Modifier.weight(1f))
        Text(
            word, fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 16.sp, color = Plof.Ink,
            modifier = Modifier.clip(RoundedCornerShape(10.dp)).background(Plof.Cream).padding(horizontal = 10.dp, vertical = 4.dp),
        )
        if (points != null) {
            Spacer(Modifier.width(6.dp))
            Text("+$points", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 16.sp, color = Plof.Gold)
        }
    }
}

@Composable
private fun RatingsPanel(p: ProfileDto) {
    if (p.ratings.isEmpty()) return
    SectionTitle(stringResource(R.string.ratings))
    Panel {
        for ((lang, r) in p.ratings.toSortedMap()) {
            Row(Modifier.fillMaxWidth().padding(vertical = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                Text(
                    stringResource(if (lang == "it") R.string.lang_it else R.string.lang_en), color = Plof.Cream,
                    style = MaterialTheme.typography.bodyLarge, modifier = Modifier.weight(1f),
                )
                TierChip(r.tier)
                Spacer(Modifier.width(10.dp))
                Text("${r.rating}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 20.sp, color = Plof.Gold)
            }
            if (r.provisional) {
                Text(stringResource(R.string.rating_provisional), color = Plof.Cream.copy(alpha = 0.6f), style = MaterialTheme.typography.labelSmall)
            }
        }
    }
}

@Composable
private fun DailyPanel(p: ProfileDto) {
    val d = p.daily ?: return
    SectionTitle(stringResource(R.string.daily))
    Panel {
        StatGrid(
            listOf(
                stringResource(R.string.stat_daily_played) to "${d.played}",
                stringResource(R.string.stat_daily_best) to (d.bestRank?.let { ordinal(it) } ?: "—"),
                stringResource(R.string.stat_daily_podiums) to "${d.podiums}",
                stringResource(R.string.stat_daily_streak) to "${d.streakCurrent} / ${d.streakBest}",
            ),
        )
    }
}

@Composable
private fun CollectionPanel(p: ProfileDto, onShop: () -> Unit) {
    SectionTitle(stringResource(R.string.collection))
    Panel {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                p.avatars?.let { Text(stringResource(R.string.collection_avatars, it.owned, it.total), color = Plof.Cream, style = MaterialTheme.typography.bodyLarge) }
                p.tiles?.let { Text(stringResource(R.string.collection_tiles, it.owned, it.total), color = Plof.Cream, style = MaterialTheme.typography.bodyLarge) }
            }
            SmallButton(stringResource(R.string.shop), onShop)
        }
    }
}

@Composable
private fun AchievementsPanel(progress: ProgressDto) {
    if (progress.achievements.isEmpty()) return
    val done = progress.achievements.count { it.unlockedAt != null }
    SectionTitle(stringResource(R.string.achievements_count, done, progress.achievements.size))
    Panel {
        for (a in progress.achievements.sortedBy { it.unlockedAt == null }) {
            val unlocked = a.unlockedAt != null
            Row(Modifier.fillMaxWidth().padding(vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                Box(
                    Modifier.size(36.dp).clip(CircleShape).background(if (unlocked) Plof.Gold else Color.Black.copy(alpha = 0.3f)),
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(
                        if (unlocked) Icons.Rounded.EmojiEvents else Icons.Rounded.Lock, null,
                        tint = if (unlocked) Plof.Ink else Plof.Cream.copy(alpha = 0.5f), modifier = Modifier.size(20.dp),
                    )
                }
                Spacer(Modifier.width(12.dp))
                Column(Modifier.weight(1f)) {
                    Text(achievementName(a.id), color = if (unlocked) Plof.Cream else Plof.Cream.copy(alpha = 0.6f), style = MaterialTheme.typography.bodyLarge)
                    val reward = listOfNotNull(
                        a.rewardRubies.takeIf { it > 0 }?.let { stringResource(R.string.reward_rubies, it) },
                        a.rewardItem?.let { itemName(it) },
                    ).joinToString(" · ")
                    if (reward.isNotEmpty()) Text(reward, color = Plof.Gold.copy(alpha = if (unlocked) 1f else 0.6f), style = MaterialTheme.typography.labelMedium)
                }
            }
        }
    }
}

/** Scelta di avatar, cornice o titolo tra quelli posseduti. */
@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Picker(slot: String, inv: Inventory?, current: String?, avatar: String, api: PlofApi, onPicked: (Inventory) -> Unit, onClose: () -> Unit) {
    val scope = rememberCoroutineScope()
    val sounds = LocalSounds.current
    var error by remember { mutableStateOf<String?>(null) }
    val owned = inv?.items?.filter { it.category == slot }?.map { it.id }.orEmpty()
    val options: List<String?> = when (slot) {
        "avatar" -> (FreeAvatars + owned).distinct()
        else -> listOf<String?>(null) + owned
    }
    fun pick(id: String?) {
        scope.launch {
            runCatching { api.equip(slot, id ?: "") }
                .onSuccess { sounds.play(Sfx.Valid); onPicked(it); onClose() }
                .onFailure { error = it.code() }
        }
    }
    AlertDialog(
        onDismissRequest = onClose,
        containerColor = Plof.FeltDark,
        title = {
            Text(
                stringResource(when (slot) { "avatar" -> R.string.change_avatar; "frame" -> R.string.cat_frame; else -> R.string.cat_title }),
                color = Plof.Cream, fontFamily = Fredoka, fontWeight = FontWeight.Bold,
            )
        },
        text = {
            Column {
                if (inv == null) Loading()
                FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    for (id in options) {
                        val sel = id == current
                        when (slot) {
                            "title" -> Text(
                                id?.let { itemName(it) } ?: stringResource(R.string.none),
                                fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 15.sp,
                                color = if (sel) Plof.Ink else Plof.Cream,
                                modifier = Modifier.clip(RoundedCornerShape(50)).background(if (sel) Plof.Gold else Color.Black.copy(alpha = 0.3f))
                                    .clickable { pick(id) }.padding(horizontal = 14.dp, vertical = 8.dp),
                            )
                            else -> Box(
                                Modifier.size(70.dp).clip(CircleShape)
                                    .border(3.dp, if (sel) Plof.Gold else Color.Transparent, CircleShape)
                                    .clickable { pick(id) },
                                contentAlignment = Alignment.Center,
                            ) {
                                if (slot == "avatar") Portrait(id, 62.dp)
                                else if (id == null) Text(stringResource(R.string.none), color = Plof.Cream, style = MaterialTheme.typography.labelMedium, textAlign = TextAlign.Center)
                                else Portrait(avatar, 62.dp, frame = id)
                                if (sel) Icon(Icons.Rounded.CheckCircle, null, tint = Plof.Gold, modifier = Modifier.align(Alignment.BottomEnd).size(20.dp))
                            }
                        }
                    }
                }
                if (slot != "avatar" && owned.isEmpty() && inv != null) {
                    Spacer(Modifier.height(10.dp))
                    Text(stringResource(R.string.nothing_owned), color = Plof.Cream.copy(alpha = 0.7f), style = MaterialTheme.typography.bodyMedium)
                }
                error?.let { Text(app.plof.game.core.ui.errorText(it), color = Plof.Invalid, modifier = Modifier.padding(top = 8.dp)) }
            }
        },
        confirmButton = { TextButton(onClose) { Text(stringResource(R.string.close), color = Plof.Cream) } },
    )
}
