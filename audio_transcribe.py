"""Local polyphonic audio transcription for CAZY Lyre."""

import argparse
import json
import math
import os
import shutil
import subprocess
import tempfile
import time
from collections import defaultdict
from pathlib import Path

import librosa
import numpy as np
from audioread import DecodeError
from basic_pitch import ICASSP_2022_MODEL_PATH, FilenameSuffix, build_icassp_2022_model_path
from basic_pitch import inference
from basic_pitch.note_creation import model_output_to_notes


RATE = inference.AUDIO_SAMPLE_RATE
HOP = 256


def progress(text):
    print("CAZY_PROGRESS " + text, flush=True)


class PitchModel(inference.Model):
    def __init__(self):
        if not inference.ONNX_PRESENT:
            super().__init__(ICASSP_2022_MODEL_PATH)
            self.backend = "Basic Pitch"
            return
        ort = inference.ort
        options = ort.SessionOptions()
        options.intra_op_num_threads = 2
        providers = ["CPUExecutionProvider"]
        if "CUDAExecutionProvider" in ort.get_available_providers():
            providers.insert(0, "CUDAExecutionProvider")
        self.model_type = self.MODEL_TYPES.ONNX
        self.model = ort.InferenceSession(str(build_icassp_2022_model_path(FilenameSuffix.onnx)),
                                          sess_options=options, providers=providers)
        self.backend = self.model.get_providers()[0].replace("ExecutionProvider", "")


def predict(audio, model, start, span, label):
    # Use Basic Pitch's windowing, frame alignment and overlap removal.
    overlap_frames = 30
    overlap = overlap_frames * inference.FFT_HOP
    stride = inference.AUDIO_N_SAMPLES - overlap
    padded = np.pad(audio, (overlap // 2, 0))
    total = math.ceil(len(padded) / stride)
    output = defaultdict(list)
    started = time.monotonic()
    for index, (window, _) in enumerate(inference.window_audio_file(padded, stride), 1):
        for name, value in model.predict(window[None, :, :]).items():
            output[name].append(value)
        if index == 1 or index == total or index % 8 == 0:
            remaining = (time.monotonic() - started) * max(0, total - index) / index
            progress(f"{round(start + span * min(index / total, 1))}% · {label} · "
                     f"~{math.ceil(remaining)}s left in this pass")
    return {name: inference.unwrap_output(np.concatenate(values), len(audio), overlap_frames)
            for name, values in output.items()}


def decode(output, onset, frame, minimum, rescue=True):
    return model_output_to_notes(
        output, onset, frame, min_note_len=minimum,
        include_pitch_bends=False, melodia_trick=rescue,
    )[1]


def spectral_support(spectrum, pitch, start, end):
    lo = max(0, round((start + min(0.035, (end - start) / 3)) * RATE / HOP))
    hi = max(lo + 1, round(min(end, start + 0.18) * RATE / HOP))
    if lo >= spectrum.shape[1]:
        return 0.0, 0.0
    frequency = 440 * 2 ** ((pitch - 69) / 12)
    center = frequency * (2 * (spectrum.shape[0] - 1)) / RATE
    k = int(round(center))
    if k < 5 or k + 5 >= spectrum.shape[0]:
        return 0.0, 0.0
    region = np.median(spectrum[max(0, k - 5):k + 6, lo:hi], axis=1)
    peak = float(max(region[4:7]))
    baseline = float(np.median(np.r_[region[:3], region[8:]]))
    return peak, peak / max(baseline, 1e-6)


def merge(primary, candidates, spectrum, f0=None):
    accepted = defaultdict(list)
    ranked = [(n, True) for n in primary] + [(n, False) for n in candidates]
    for (start, end, pitch, amplitude, _), trusted in sorted(
            ranked, key=lambda item: (not item[1], -item[0][3], item[0][0])):
        if any(abs(start - n[0]) < 0.048 or min(end, n[1]) - max(start, n[0])
               > 0.65 * min(end - start, n[1] - n[0]) for n in accepted[pitch]):
            continue
        peak, ratio = spectral_support(spectrum, pitch, start, end)
        voiced = False
        if f0 is not None:
            lo = max(0, int(start * RATE / HOP))
            hi = max(lo + 1, math.ceil(end * RATE / HOP))
            voiced = np.count_nonzero(np.abs(f0[lo:hi] - pitch) < 0.45) >= max(2, (hi - lo) / 2)
        if not trusted and not voiced and (amplitude < 0.52 or peak < 0.025 or ratio < 2.6):
            continue
        if not voiced:
            # Simultaneous octaves can be real. Limit removal to weak upper
            # activations with a stronger fundamental at the same attack.
            overtone = any(abs(start - n[0]) < 0.045 and amplitude < 0.78 * n[3]
                           for interval in (12, 19, 24) for n in accepted[pitch - interval])
            if overtone or (amplitude < 0.45 and (peak < 0.014 or ratio < 1.2)):
                continue
        accepted[pitch].append((start, end, pitch, amplitude))
    return sorted(note for notes in accepted.values() for note in notes)


PROFILES = ("fast", "balanced", "high", "maximum")


def analyze(path, profile, focus, model=None):
    automatic = profile.startswith("auto-")
    profile = {"auto-fast": "balanced", "auto-high": "high",
               "auto-maximum": "maximum"}.get(profile, profile)
    progress("5% · Decoding audio")
    audio = decode_audio(path)
    if len(audio) < RATE // 10 or not np.isfinite(audio).all():
        raise ValueError("A valid audio signal at least 100 ms long is required")
    if float(np.max(np.abs(audio))) < 1e-5:
        return {"notes": [], "bpm": 0, "beats": [], "key": "", "confidence": 0}
    if focus in ("lead", "backing"):
        from audio_focus import focus_signal
        audio = focus_signal(audio, focus)
    model = model or PitchModel()
    output = predict(audio, model, 10, 55, f"Polyphonic pitch and attacks ({model.backend})")
    primary = decode(output, 0.50, 0.30, 11)
    notes = [n[:4] for n in primary]
    if profile != "fast":
        progress("68% · Checking pitch and timing against the spectrum")
        spectrum = np.abs(librosa.stft(audio, n_fft=4096, hop_length=HOP))
        primary = decode(output, 0.50, 0.30, 7, rescue=False) + primary
        candidates = []
        f0 = None
        if profile in ("high", "maximum"):
            progress("73% · Separating harmonic and percussive audio")
            harmonic, _ = librosa.effects.hpss(audio, margin=(1.8, 2.0))
            peak = float(np.max(np.abs(harmonic)))
            if peak > 1e-4:
                harmonic = harmonic * min(2.0, 0.9 / peak)
                separated = predict(harmonic, model, 74, 15, "Harmonic transcription")
                candidates += decode(separated, 0.42, 0.27, 4)
                if profile == "maximum":
                    progress("90% · Tracking the predominant fundamental")
                    f0 = fundamental_track(harmonic)
        notes = merge(primary, candidates, spectrum, f0)
    uncertain = []
    if automatic:
        uncertain = uncertain_sections(audio, notes)
        # A short, targeted second source view avoids discarding the original
        # mix or repeating neural inference across the whole song.
        limit = {"balanced": 2, "high": 5, "maximum": 12}[profile]
        if uncertain:
            from audio_focus import focus_signal
            progress("91% · Refining passages with weak pitch evidence")
            rescues = []
            selected = sorted(uncertain, key=lambda region: -region[2])[:limit]
            for i, (start, end, _) in enumerate(selected, 1):
                left = max(0, start - RATE)
                right = min(len(audio), end + RATE)
                lead = focus_signal(audio[left:right], "lead")
                if np.max(np.abs(lead)) < 1e-5:
                    continue
                span = 2 / len(selected)
                refined = predict(lead, model, 91 + (i - 1) * span, span,
                                  f"Refining passage {i}/{len(selected)}")
                origin = left / RATE
                rescues.extend((onset + origin, offset + origin, pitch, amp, None)
                               for onset, offset, pitch, amp, _ in decode(refined, .42, .26, 5)
                               if start / RATE <= onset + origin < end / RATE)
            if rescues:
                notes = merge([(*note, None) for note in notes], rescues, spectrum, f0)
            uncertain = uncertain_sections(audio, notes)
    progress("94% · Estimating beat grid and key")
    envelope = librosa.onset.onset_strength(y=audio, sr=RATE, hop_length=512)
    local = None
    if profile in ("high", "maximum") and len(audio) > RATE * 12:
        local = librosa.feature.tempo(onset_envelope=envelope, sr=RATE, hop_length=512, aggregate=None)
    tempo, beats = librosa.beat.beat_track(
        onset_envelope=envelope, sr=RATE, hop_length=512, bpm=local)
    beat_ms = np.rint(librosa.frames_to_time(beats, sr=RATE, hop_length=512) * 1000)
    bpm = float(np.asarray(tempo).reshape(-1)[0])
    if len(beat_ms) > 2:
        bpm = 60000 / float(np.median(np.diff(beat_ms)))
    confidence = float(np.mean([n[3] for n in notes])) if notes else 0
    key = estimate_key(notes)
    progress("98% · Validating transcription")
    duration = len(audio) / RATE
    return {"notes": [
        {"Ms": round(max(0, start) * 1000), "EndMs": round(min(end, duration) * 1000),
         "Pitch": int(pitch), "Velocity": max(1, min(127, round(amplitude * 127)))}
        for start, end, pitch, amplitude in notes if min(end, duration) - max(0, start) >= .001
    ], "bpm": bpm, "beats": beat_ms.astype(int).tolist(), "key": key,
        "harmony": estimate_harmony(notes), "confidence": round(confidence, 3),
        "uncertain_sections": len(uncertain)}


def uncertain_sections(audio, notes):
    """Find audible regions with scant or weak pitched evidence."""
    stride = 4 * RATE
    rms_floor = .13 * float(np.sqrt(np.mean(audio ** 2)))
    upcoming = 0
    active = []
    result = []
    for start in range(0, len(audio), stride):
        end = min(start + stride, len(audio))
        active = [note for note in active if note[1] > start / RATE]
        while upcoming < len(notes) and notes[upcoming][0] < end / RATE:
            active.append(notes[upcoming])
            upcoming += 1
        if end - start < RATE // 2:
            continue
        rms = float(np.sqrt(np.mean(audio[start:end] ** 2)))
        strength = float(np.median([note[3] for note in active])) if active else 0
        if rms > max(.001, rms_floor) and strength < .56:
            result.append((start, end, rms * (.56 - strength)))
    return result


def decode_audio(path):
    try:
        audio, _ = librosa.load(path, sr=RATE, mono=True)
        return audio
    except (OSError, RuntimeError, ImportError, EOFError, DecodeError) as original:
        decoder = os.environ.get("CAZY_LYRE_FFMPEG") or shutil.which("ffmpeg")
        if not decoder:
            try:
                import imageio_ffmpeg
                decoder = imageio_ffmpeg.get_ffmpeg_exe()
            except (ImportError, RuntimeError):
                raise RuntimeError(
                    "Could not decode this audio. Run Setup Audio Engine to install the FFmpeg decoder."
                ) from original
        with tempfile.TemporaryDirectory() as folder:
            wave = Path(folder) / "decoded.wav"
            flags = subprocess.CREATE_NO_WINDOW if os.name == "nt" else 0
            result = subprocess.run([decoder, "-nostdin", "-v", "error", "-i", str(path),
                                     "-vn", "-ac", "1", "-ar", str(RATE), str(wave)],
                                    capture_output=True, creationflags=flags, timeout=180)
            if result.returncode:
                raise RuntimeError(result.stderr.decode("utf-8", errors="replace")) from original
            audio, _ = librosa.load(wave, sr=RATE, mono=True)
            return audio


def fundamental_track(audio):
    # Bound pYIN's Viterbi memory on full songs. Keep one second of context
    # on each side and align every interior frame to the original clock.
    count = len(audio) // HOP + 1
    step = RATE * 20 // HOP
    overlap = RATE // HOP
    result = np.full(count, np.nan)
    for start in range(0, count, step):
        stop = min(count, start + step)
        left, right = max(0, start - overlap), min(count, stop + overlap)
        frequency, _, probability = librosa.pyin(
            audio[left * HOP:right * HOP], fmin=65.4, fmax=1568, sr=RATE,
            hop_length=HOP, resolution=.2,
        )
        result[start:stop] = librosa.hz_to_midi(
            np.where(probability >= 0.65, frequency, np.nan))[start-left:stop-left]
    return result


ROOTS = ("C", "C#", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B")


def estimate_harmony(notes):
    active = []
    harmony = []
    for start, end, pitch, amplitude in notes:
        active = [note for note in active if note[1] >= start + .06]
        if end < start + .07:
            continue
        active.append((pitch, end, amplitude))
        weights = np.zeros(12)
        for midi, _, strength in active:
            weights[midi % 12] += strength
        if np.count_nonzero(weights) < 3:
            continue
        candidates = sorted(
            (sum(weights[(root + interval) % 12] for interval in (0, third, 7)),
             ROOTS[root] + suffix)
            for root in range(12) for third, suffix in ((4, ""), (3, "m"))
            if all(weights[(root + interval) % 12] > 0 for interval in (0, third, 7)))
        if not candidates or candidates[-1][0] < .67 * weights.sum():
            continue
        label = candidates[-1][1]
        if not harmony or label != harmony[-1]["label"]:
            harmony.append({"ms": round(max(0, start) * 1000), "label": label})
    return harmony


def estimate_key(notes):
    pitch_classes = np.zeros(12)
    for start, end, pitch, amplitude in notes:
        pitch_classes[pitch % 12] += min(2, end - start) * amplitude
    if np.count_nonzero(pitch_classes) < 4:
        return ""
    major = [6.35, 2.23, 3.48, 2.33, 4.38, 4.09, 2.52, 5.19, 2.39, 3.66, 2.29, 2.88]
    minor = [6.33, 2.68, 3.52, 5.38, 2.60, 3.53, 2.54, 4.75, 3.98, 2.69, 3.34, 3.17]
    if np.std(pitch_classes) < 1e-8:
        return ""
    scores = sorted((float(np.corrcoef(pitch_classes, np.roll(weights, root))[0, 1]),
                     f"{ROOTS[root]} {mode}") for mode, weights in
                    (("major", major), ("minor", minor)) for root in range(12))
    return scores[-1][1] if scores[-1][0] >= 0.5 and scores[-1][0] - scores[-2][0] >= 0.035 else ""


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("source")
    parser.add_argument("output", type=Path)
    parser.add_argument("profile", choices=(*PROFILES, "auto-fast", "auto-high", "auto-maximum"))
    parser.add_argument("focus", choices=("mix", "lead", "backing"))
    args = parser.parse_args()
    args.output.write_text(json.dumps(analyze(args.source, args.profile, args.focus),
                                      allow_nan=False), encoding="utf-8")


if __name__ == "__main__":
    main()
