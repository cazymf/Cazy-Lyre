# CAZY Lyre audio overhaul checkpoint

## 3.16.0 automatic conversion

- Implemented the default one-click audio flow with Fast, High Accuracy and Maximum Accuracy Automatic, optional Expert Mode, cached evidence, and targeted reprocessing of low-evidence regions.
- Added automatic evaluation of three playable arrangement variants across all 12 transposition classes, conditional chord rolls, a recommended preview, and distinct alternatives with uncertainty messaging.
- The Windows workflow test covers all three modes and real Windows MIDI playback. See [TESTING.md](TESTING.md) for the repeatable benchmark and [ROADMAP.md](ROADMAP.md) for remaining studio work.

## 3.15.0 audio transcription

- Release work starts at GitHub main `2d104a5` (v3.13.1). The separate local Song Generator checkpoint for v3.14.0 is in its original checkout and is not part of the audio release.
- Implemented the four audio profiles, local polyphonic transcription with spectral checks, harmonic separation, bounded pYIN, timing and duration capture, tempo/key/triad estimates, and a validated editable Windsong preview. MIDI, visual overlay, and Hybrid retain their original conversion path.
- Version is set to 3.15.0. The existing release workflow publishes the updater-compatible ZIP and SHA-256 on pushes to main.
- Benchmark commands, results and limitations are in [AUDIO_ENGINE.md](AUDIO_ENGINE.md). Follow-up work includes annotated real-world genre benchmarks and quantitative comparison of stem separation and a CUDA-enabled environment.
