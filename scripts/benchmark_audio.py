"""Compare the released and new detectors on annotated MP3 fixtures."""

import argparse
import json
import sys
import time
from pathlib import Path

import librosa
import mir_eval
import numpy as np
import soundfile as sf

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import audio_transcribe as engine


STYLES = {
    "piano": (0.21, 0.23, (1, .5, .25, .1), .0),
    "orchestral": (0.34, 0.61, (1, .65, .4, .2), .0),
    "anime-style": (0.13, 0.13, (1, .73, .31, .1), .025),
    "rap-backing": (0.25, 0.22, (1, .22, .1), .09),
    "electronic": (0.10, 0.09, (1, .41, .34, .23), .06),
    "complex-instrumental": (0.16, 0.29, (1, .47, .42, .27, .12), .04),
}


def fixtures(directory):
    for style, (spacing, length, harmonics, noise) in STYLES.items():
        rate = 44100
        random = np.random.default_rng(44)
        signal = np.zeros(rate * 10)
        reference = []
        for i in range(22):
            start = .28 + i * spacing + (0.075 * (i - 12) if i > 12 else 0)
            melody = [72, 74, 76, 79, 77, 76, 74, 72, 69, 71, 72][i % 11]
            pitches = [melody]
            if i % 3 == 0:
                pitches += [(48, 53, 55)[i // 3 % 3], (64, 65, 67)[i // 3 % 3]]
            for j, pitch in enumerate(pitches):
                duration = length * (1 if j == 0 else 1.6)
                t = np.arange(round(duration * rate)) / rate
                attack = .04 if style == "orchestral" else .008
                envelope = np.minimum(t / attack, 1) * np.minimum((duration - t) / .025, 1)
                if style == "piano":
                    envelope *= np.exp(-6 * t)
                phase = 2 * np.pi * librosa.midi_to_hz(pitch) * t
                voice = sum(gain * np.sin((h + 1) * phase) for h, gain in enumerate(harmonics))
                offset = round(start * rate)
                signal[offset:offset + len(t)] += (.18 if j == 0 else .105) * envelope * voice
                reference.append((start, start + duration, pitch))
            if noise > 0 and i % 2 == 0:
                offset = round(start * rate)
                hit = random.normal(0, noise, 3000) * np.exp(-np.arange(3000) / 480)
                signal[offset:offset + len(hit)] += hit
        path = directory / (style + ".mp3")
        sf.write(path, signal / max(1, np.max(np.abs(signal)) / .92), rate)
        yield path, sorted(reference)


def score(reference, notes):
    if not notes:
        return [0, 0, 0, len(reference), None, None, 0]
    target = np.asarray(reference)
    predicted = np.asarray(notes)
    ref_hz = librosa.midi_to_hz(target[:, 2])
    est_hz = librosa.midi_to_hz(predicted[:, 2])
    matches = mir_eval.transcription.match_notes(
        target[:, :2], ref_hz, predicted[:, :2], est_hz, offset_ratio=None, onset_tolerance=.05)
    precision = len(matches) / len(notes)
    recall = len(matches) / len(reference)
    onset = np.mean([abs(target[i, 0] - predicted[j, 0]) for i, j in matches]) if matches else None
    # Interval error between consecutive matched melody/chord attacks. Octaves
    # count as pitch errors, and matching is one-to-one.
    attacks = sorted({(target[i, 0], predicted[j, 0]) for i, j in matches})
    rhythm = np.mean([abs((b[0] - a[0]) - (b[1] - a[1]))
                      for a, b in zip(attacks, attacks[1:])]) if len(attacks) > 1 else None
    duration_matches = mir_eval.transcription.match_notes(
        target[:, :2], ref_hz, predicted[:, :2], est_hz, onset_tolerance=.05)
    return [round(100 * precision, 1), round(100 * recall, 1), len(notes) - len(matches),
            len(reference) - len(matches), None if onset is None else round(1000 * onset, 1),
            None if rhythm is None else round(1000 * rhythm, 1), len(duration_matches)]


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("work", type=Path)
    parser.add_argument("--real", action="store_true", help="Also re-encode public librosa examples to MP3")
    parser.add_argument("--automatic", action="store_true", help="Compare 3.15 profiles to one-click modes")
    parser.add_argument("--deep", action="store_true", help="Compare Maximum to bounded independent review modes")
    args = parser.parse_args()
    args.work.mkdir(parents=True, exist_ok=True)
    model = engine.PitchModel()
    legacy_model = None if args.automatic or args.deep else engine.inference.Model(engine.ICASSP_2022_MODEL_PATH)
    jobs = list(fixtures(args.work))
    if args.real:
        for key in ("brahms", "nutcracker", "vibeace", "choice", "trumpet"):
            signal, rate = librosa.load(librosa.example(key), duration=20, sr=44100)
            path = args.work / ("recorded-" + key + ".mp3")
            sf.write(path, signal, rate)
            jobs.append((path, None))
    results = []
    for path, reference in jobs:
        if args.deep:
            profiles = ("auto-maximum", "auto-extreme", "auto-insane", "auto-convergence")
        elif args.automatic:
            profiles = ("balanced", "high", "maximum", "auto-fast", "auto-high", "auto-maximum")
        else:
            profiles = ("legacy", *engine.PROFILES)
        for profile in profiles:
            started = time.perf_counter()
            if profile == "legacy":
                _, _, events = engine.inference.predict(path, legacy_model)
                notes = [note[:3] for note in events]
            else:
                result = engine.analyze(path, profile, "mix", model)
                notes = [(n["Ms"]/1000, n["EndMs"]/1000, n["Pitch"]) for n in result["notes"]]
            row = {"file": path.name, "profile": profile, "seconds": round(time.perf_counter()-started, 3),
                   "notes": len(notes), "metrics": score(reference, notes) if reference else None}
            if profile != "legacy":
                row["reviewed_sections"] = len(result.get("review_history", []))
                row["accepted_review_notes"] = sum(r["accepted"] for r in result.get("review_history", []))
            results.append(row)
            print(json.dumps(row), flush=True)
            (args.work / "results.json").write_text(json.dumps(results, indent=2), encoding="utf-8")


if __name__ == "__main__":
    main()
