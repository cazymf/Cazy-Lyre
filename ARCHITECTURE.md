# CAZY Lyre architecture

The Windows converter defaults to **Import → Convert → Preview → Play** for audio. High Accuracy Automatic is selected on launch. The app displays the recommended arrangement when conversion finishes. Alternative previews are available when the candidates differ. Expert Mode exposes existing model profiles, source focus, timing controls, local editing and optional AI arrangement. MIDI and video keep their established conversion controls.

The embedded Python worker decodes the source and runs Basic Pitch with CPU ONNX or an available CUDA provider. Fast Automatic uses the shorter-note decoder and spectral corroboration. High Accuracy Automatic compares the original and harmonically separated signals. Maximum Accuracy Automatic also uses predominant pitch from pYIN. Audible low-evidence passages trigger another pass over a lead-isolated window with context. Candidates from the lead pass are time-aligned and need support from the original spectrum or the predominant pitch track. A bounded per-mode, in-memory cache retains results for the last unchanged source.

Go searches all 12 transposition classes for three arrangement variants. The arrangement rank favors keeping the melody, preserving its intervals, leaving space between repeated attacks and limiting dense chords. Full Harmony rolls some inner voices when there is room before the next attack. The result is ranked on arrangement heuristics. A ranking or a neural activation is not a measured accuracy percentage. The same validated event list drives Windows MIDI playback and explicit AHK export.

## Additional models considered

- [MuScriptor](https://github.com/muscriptor/muscriptor) provides multi-instrument transcription. Its weights require a Hugging Face login and acceptance of CC BY-NC 4.0.
- [YourMT3+](https://github.com/mimbres/YourMT3) is a multi-track candidate with GPL-3.0 repository code. Its checkpoint and integration terms should be assessed independently before distribution.
- [Transkun V2](https://github.com/Yujia-Yan/Transkun) is a piano-specific model with a default checkpoint and MIT-licensed repository code.

These three models were reviewed at the documentation level. They were not installed, benchmarked or used for automatic routing. The released routing chooses among available DSP and pitch-estimation passes.

## Bounded review and storage in 3.17

The optional Extreme, Insane and Convergence modes raise the section budget and allow up to one, two or three additional review rounds. A challenger selects audible weak-evidence regions. An investigator transcribes overlapping harmonic or foreground views. The judge checks new notes against the original spectrum, suppresses competing harmonics, and requires predominant-pitch corroboration when that track exists. It rejects duplicate or overlapping proposals and preserves previous accepted events. If a round adds no corroborated events, refinement stops. Structured section bounds, method and proposal counts travel with the transcription.

Set `CAZY_LYRE_STORAGE` to an absolute path on G: or E: to override automatic drive selection. Models, worker scratch, the audio installer environment, pip and Numba caches, and versioned transcription results live below that root. The app can reuse an existing installation for compatibility. It copies the bundled ONNX model to the selected drive before loading it. Completed transcriptions are indexed by source SHA-256, engine version and profile. The app prunes its own completed analysis files above 256 MiB. Set `CAZY_LYRE_DISABLE_CACHE=1` to disable disk caching.

Audio workers run hidden and below normal priority. CPU inference uses up to two threads and drops to one under memory pressure. Set `CAZY_LYRE_CPU_THREADS=1` for a fixed one-thread limit or `CAZY_LYRE_DEVICE=cpu` to avoid CUDA. Cancellation stops the automatic worker and preserves the previous playable preview. Completed transcriptions can be reused across restarts. A cancelled partial review restarts on the next attempt.

Playback speed scales a copy of the prepared score, independently of detection and export. The same monotonic deadline scheduler supports the Windows MIDI sink and the test suite's in-memory MIDI sink.
