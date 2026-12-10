"""Exercise the independent evidence judge without an audio output device."""

import sys
import unittest
from pathlib import Path

import librosa
import numpy as np

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from audio_transcribe import HOP, RATE, judge_proposals, predominant_proposals


class ReviewTests(unittest.TestCase):
    def test_spectral_evidence_and_duplicate_rejection(self):
        signal = np.zeros(RATE)
        attack, release = RATE // 5, RATE // 2
        time = np.arange(release - attack) / RATE
        signal[attack:release] = .5 * np.sin(2 * np.pi * 440 * time)
        spectrum = np.abs(librosa.stft(signal, n_fft=4096, hop_length=HOP))
        track = np.full(1 + RATE // HOP, np.nan)
        track[20:41] = 69
        proposals = predominant_proposals(track)
        self.assertEqual(len(proposals), 1)
        self.assertEqual(judge_proposals(proposals, [], spectrum, track), proposals)
        self.assertEqual(judge_proposals(proposals, proposals, spectrum, track), [])
        self.assertEqual(judge_proposals(proposals, [], np.zeros_like(spectrum), track), [])
        self.assertEqual(judge_proposals(proposals, [], spectrum, track + 12), [])


if __name__ == "__main__":
    unittest.main()
