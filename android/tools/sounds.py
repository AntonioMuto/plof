"""Genera effetti sonori e musiche di Plof! (tutto sintetizzato qui, nessun campione esterno).

Uso:  python tools/sounds.py      (dalla cartella android/)
Scrive WAV mono 16 bit in app/src/main/res/raw/. Richiede numpy e scipy.

Scelte: suoni morbidi e brevi (legno, campanelle, marimba), niente frequenze acute insistenti;
gli avvisi del tempo sono battiti bassi e tic di legno, non bip.
"""

import os
import wave

import numpy as np
from scipy.signal import butter, sosfilt

SR = 22050
OUT = os.path.join(os.path.dirname(__file__), "..", "app", "src", "main", "res", "raw")
rng = np.random.default_rng(7)


def t_axis(dur):
    return np.arange(int(dur * SR)) / SR


def env(dur, attack=0.004, decay=0.25):
    t = t_axis(dur)
    a = np.clip(t / max(attack, 1e-4), 0, 1)
    return a * np.exp(-t / decay)


def lowpass(x, hz, order=2):
    return sosfilt(butter(order, hz, "low", fs=SR, output="sos"), x)


def highpass(x, hz, order=2):
    return sosfilt(butter(order, hz, "high", fs=SR, output="sos"), x)


def bandpass(x, lo, hi, order=2):
    return sosfilt(butter(order, [lo, hi], "band", fs=SR, output="sos"), x)


def note_hz(n):
    """n = semitoni da A4 (440 Hz)."""
    return 440.0 * 2 ** (n / 12)


# --------------------------------------------------------------------------- strumenti


def marimba(f, dur=0.6, bright=1.0):
    t = t_axis(dur)
    x = np.sin(2 * np.pi * f * t) * np.exp(-t / 0.32)
    x += 0.35 * bright * np.sin(2 * np.pi * f * 4.0 * t) * np.exp(-t / 0.05)
    x += 0.12 * bright * np.sin(2 * np.pi * f * 9.9 * t) * np.exp(-t / 0.012)
    return x * np.clip(t / 0.002, 0, 1)


def bell(f, dur=1.2, decay=0.5):
    t = t_axis(dur)
    x = np.zeros_like(t)
    for ratio, amp, d in [(1, 1, 1), (2.0, 0.45, 0.6), (3.01, 0.22, 0.35), (4.17, 0.12, 0.22), (5.43, 0.06, 0.15)]:
        x += amp * np.sin(2 * np.pi * f * ratio * t) * np.exp(-t / (decay * d))
    return x * np.clip(t / 0.003, 0, 1)


def pluck(f, dur=0.7, decay=0.35, bright=0.6):
    """Corda pizzicata additiva: armoniche alte che si spengono prima."""
    t = t_axis(dur)
    x = np.zeros_like(t)
    for k in range(1, 9):
        if f * k > SR / 2.2:
            break
        x += (bright ** (k - 1)) / k * np.sin(2 * np.pi * f * k * t) * np.exp(-t * k / decay / 2.2)
    return x * np.clip(t / 0.003, 0, 1)


def pad(freqs, dur, attack=0.6, release=0.8, cutoff=1400):
    t = t_axis(dur)
    x = np.zeros_like(t)
    for f in freqs:
        for det in (-0.08, 0.0, 0.09):
            ph = rng.uniform(0, 2 * np.pi)
            fr = f * 2 ** (det / 12)
            # dente di sega morbido (poche armoniche)
            for k in range(1, 7):
                x += np.sin(2 * np.pi * fr * k * t + ph * k) / k / 3
    x = lowpass(x, cutoff)
    e = np.minimum(np.clip(t / attack, 0, 1), np.clip((dur - t) / release, 0, 1))
    return x * e / max(len(freqs), 1)


def wood(f=900, dur=0.09):
    t = t_axis(dur)
    n = bandpass(rng.standard_normal(len(t)), f * 0.7, f * 1.5) * np.exp(-t / 0.012)
    tone = np.sin(2 * np.pi * f * t) * np.exp(-t / 0.02)
    return 0.6 * tone + 0.8 * n / (np.abs(n).max() + 1e-9)


def kick(dur=0.32):
    t = t_axis(dur)
    f = 45 + 90 * np.exp(-t / 0.04)
    ph = 2 * np.pi * np.cumsum(f) / SR
    return np.sin(ph) * np.exp(-t / 0.12)


def shaker(dur=0.06, level=1.0):
    t = t_axis(dur)
    n = highpass(rng.standard_normal(len(t)), 5000)
    return level * n * np.clip(t / 0.008, 0, 1) * np.exp(-t / 0.018)


def clap(dur=0.2):
    t = t_axis(dur)
    n = bandpass(rng.standard_normal(len(t)), 900, 3500)
    e = np.exp(-t / 0.05)
    for d in (0.0, 0.011, 0.022):
        e += 0.6 * np.exp(-np.clip(t - d, 0, None) / 0.006) * (t >= d)
    return n * e / 3


def bass(f, dur):
    t = t_axis(dur)
    x = np.sin(2 * np.pi * f * t) + 0.25 * np.sin(4 * np.pi * f * t)
    e = np.minimum(np.clip(t / 0.01, 0, 1), np.clip((dur - t) / 0.05, 0, 1))
    return x * e * np.exp(-t / 0.6)


# --------------------------------------------------------------------------- utilità


def mix(length, parts):
    out = np.zeros(int(length * SR) + 1)
    for start, x, gain in parts:
        i = int(start * SR)
        n = min(len(x), len(out) - i)
        if n > 0:
            out[i:i + n] += gain * x[:n]
    return out


def fade_out(x, ms=20):
    n = min(len(x), int(SR * ms / 1000))
    x = x.copy()
    x[-n:] *= np.linspace(1, 0, n)
    return x


def save(name, x, peak=0.7):
    x = np.asarray(x, dtype=np.float64)
    m = np.abs(x).max()
    if m > 0:
        x = x / m * peak
    data = (np.clip(x, -1, 1) * 32767).astype("<i2")
    os.makedirs(OUT, exist_ok=True)
    with wave.open(os.path.join(OUT, name + ".wav"), "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(SR)
        w.writeframes(data.tobytes())
    print(f"{name}.wav  {len(data) / SR:5.2f}s  {len(data) * 2 // 1024} KB")


# --------------------------------------------------------------------------- effetti

C5 = note_hz(3)


def effects():
    # tessera che cade sul feltro: tonfo legnoso corto (l'app varia l'altezza per riga)
    t = t_axis(0.16)
    thump = np.sin(2 * np.pi * (180 + 160 * np.exp(-t / 0.015)) * t) * np.exp(-t / 0.045)
    save("sfx_drop", fade_out(0.9 * thump + 0.35 * wood(1300, 0.16)), 0.75)

    # posa automatica: "bloop" che scende, simpatico ma discreto
    t = t_axis(0.32)
    f = 700 * np.exp(-t / 0.18) + 220
    save("sfx_auto", fade_out(np.sin(2 * np.pi * np.cumsum(f) / SR) * env(0.32, 0.005, 0.12)), 0.55)

    # nota delle lettere: marimba in Do, l'app la intona sulla scala pentatonica
    save("sfx_note", fade_out(marimba(C5, 0.5)), 0.6)

    # parola valida: arpeggio di campanelle Do-Mi-Sol-Do
    parts = [(i * 0.06, bell(note_hz(n), 1.0, 0.35), 1.0 - i * 0.1) for i, n in enumerate([3, 7, 10, 15])]
    save("sfx_valid", fade_out(mix(1.2, parts), 120), 0.65)

    # parola lunga: arpeggio più ampio e scintillio
    seq = [3, 7, 10, 15, 19, 22, 27]
    parts = [(i * 0.055, bell(note_hz(n), 1.4, 0.4), 1.0 - i * 0.07) for i, n in enumerate(seq)]
    parts += [(0.3 + k * 0.04, bell(note_hz(27 + (k % 3) * 5), 0.4, 0.08), 0.25) for k in range(8)]
    save("sfx_valid_big", fade_out(mix(1.8, parts), 200), 0.7)

    # già trovata: due note morbide che scendono
    parts = [(0, marimba(note_hz(-2), 0.4, 0.5), 1), (0.09, marimba(note_hz(-5), 0.45, 0.5), 0.9)]
    save("sfx_duplicate", fade_out(mix(0.6, parts)), 0.45)

    # parola non valida: "bonk" basso e ovattato, non una sirena
    t = t_axis(0.3)
    f = 220 * np.exp(-t / 0.25)
    x = np.sin(2 * np.pi * np.cumsum(f) / SR) + 0.3 * np.sin(4 * np.pi * np.cumsum(f) / SR)
    save("sfx_invalid", fade_out(lowpass(x * env(0.3, 0.004, 0.09), 900)), 0.5)

    # conto alla rovescia e via
    save("sfx_count", fade_out(bell(note_hz(-2), 0.5, 0.18)), 0.5)
    chord = mix(1.0, [(0, bell(note_hz(n), 1.0, 0.4), 1) for n in (3, 7, 10, 15)])
    save("sfx_go", fade_out(chord, 150), 0.6)

    # avvisi del tempo: tic di legno (tessera in scadenza) e battito (ultimi secondi)
    save("sfx_tick", fade_out(wood(1100, 0.07)), 0.4)
    t = t_axis(0.5)

    def beat(t0, g):
        tt = np.clip(t - t0, 0, None)
        # fondamentale a ~95 Hz con armoniche: si sente anche dall'altoparlante del telefono
        tone = sum(a * np.sin(2 * np.pi * 95 * k * tt) for k, a in [(1, 1), (2, 0.6), (3, 0.3)])
        return g * (t >= t0) * tone * np.exp(-tt / 0.06) * np.clip(tt / 0.006, 0, 1)

    save("sfx_heart", fade_out(lowpass(beat(0, 1.0) + beat(0.17, 0.7), 650)), 0.8)

    # fine del tempo: gong morbido
    t = t_axis(2.2)
    gong = sum(a * np.sin(2 * np.pi * f * t) * np.exp(-t / d)
               for f, a, d in [(110, 1, 1.2), (220.5, 0.5, 0.8), (331, 0.3, 0.5), (467, 0.2, 0.35), (612, 0.1, 0.25)])
    save("sfx_end", fade_out(gong * np.clip(t / 0.01, 0, 1), 300), 0.6)

    # risultato: piccola fanfara di marimba
    seq = [(0, 3), (0.12, 7), (0.24, 10), (0.36, 15), (0.6, 14), (0.72, 15)]
    parts = [(s, marimba(note_hz(n), 0.6), 1) for s, n in seq] + [(0.6, bell(note_hz(15), 1.2, 0.5), 0.5)]
    save("sfx_result", fade_out(mix(1.8, parts), 200), 0.65)

    # tocco dei pulsanti
    t = t_axis(0.08)
    pop = np.sin(2 * np.pi * (500 + 500 * np.exp(-t / 0.01)) * t) * env(0.08, 0.002, 0.02)
    save("sfx_tap", fade_out(pop), 0.45)


# --------------------------------------------------------------------------- musica


def loop(length, parts):
    """Mixa e riavvolge la coda sull'inizio: il brano gira senza stacchi."""
    total = mix(length + 3, parts)
    n = int(length * SR)
    out = total[:n].copy()
    tail = total[n:]
    out[:len(tail)] += tail[: n]
    return out


CHORDS_MENU = [  # (basso, accordo) in semitoni da A4
    (-21, [-9, -5, -2, 2]),   # Do maj7
    (-24, [-12, -9, -5, -2]),  # La m7
    (-28, [-16, -12, -9, -5]),  # Fa maj7
    (-26, [-14, -10, -7, -2]),  # Sol 6
]


def menu_music():
    bpm, bars = 84, 8
    beat = 60 / bpm
    length = bars * 4 * beat
    parts = []
    for bar in range(bars):
        root, chord = CHORDS_MENU[(bar // 2) % 4]
        t0 = bar * 4 * beat
        if bar % 2 == 0:
            parts.append((t0, pad([note_hz(n) for n in chord], 8 * beat + 0.8, 1.2, 1.0, 1100), 0.22))
            parts.append((t0, bass(note_hz(root), 3.5 * beat), 0.42))
            parts.append((t0 + 4 * beat, bass(note_hz(root + 7), 3.5 * beat), 0.32))
        arp = [0, 1, 2, 3, 2, 1, 3, 2] if bar % 2 == 0 else [1, 2, 3, 2, 0, 2, 3, 1]
        for k, idx in enumerate(arp):
            parts.append((t0 + k * beat / 2, pluck(note_hz(chord[idx] + 12), 1.2, 0.5, 0.5), 0.2 - 0.02 * (k % 2)))
        for k in range(8):
            parts.append((t0 + k * beat / 2, shaker(level=0.5 if k % 2 else 0.25), 0.05))
    # campanella che chiude ogni giro
    melody = [(1, 14), (3, 10), (5, 12), (7, 7)]
    for bar, n in melody:
        parts.append((bar * 4 * beat + 2 * beat, bell(note_hz(n + 12), 2.0, 0.6), 0.1))
    save("music_menu", loop(length, parts), 0.55)


CHORDS_GAME = [
    (-28, [-16, -12, -9]),  # Fa
    (-26, [-14, -10, -7]),  # Sol
    (-29, [-17, -14, -10]),  # Mi m
    (-24, [-12, -9, -5]),  # La m
]


def game_music():
    bpm, bars = 112, 8
    beat = 60 / bpm
    length = bars * 4 * beat
    parts = []
    motif = [0, None, 2, 1, None, 2, 0, None]
    for bar in range(bars):
        root, chord = CHORDS_GAME[bar % 4]
        t0 = bar * 4 * beat
        parts.append((t0, kick(), 0.5))
        parts.append((t0 + 2 * beat, kick(), 0.42))
        parts.append((t0 + beat, clap(), 0.18))
        parts.append((t0 + 3 * beat, clap(), 0.18))
        for k in range(8):
            parts.append((t0 + k * beat / 2, shaker(level=1.0 if k % 2 else 0.5), 0.07))
            bn = root + (12 if k in (3, 7) else 0)
            parts.append((t0 + k * beat / 2, bass(note_hz(bn), beat / 2 * 0.9), 0.3))
        for k, idx in enumerate(motif):
            if idx is not None and not (bar % 4 == 3 and k > 4):
                parts.append((t0 + k * beat / 2, marimba(note_hz(chord[idx] + 24), 0.5, 0.7), 0.17))
        parts.append((t0, pad([note_hz(n + 12) for n in chord], 4 * beat + 0.3, 0.3, 0.3, 1600), 0.09))
    save("music_game", loop(length, parts), 0.55)


if __name__ == "__main__":
    effects()
    menu_music()
    game_music()
