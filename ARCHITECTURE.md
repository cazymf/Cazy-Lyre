# CAZY Lyre architecture

The Windows converter defaults to **Import → Convert → Preview → Play** for audio. High Accuracy Automatic is selected on launch. The app displays the recommended arrangement when conversion finishes. Alternative previews are available when the candidates differ. Expert Mode exposes existing model profiles, source focus, timing controls, local editing and optional AI arrangement. MIDI and video keep their established conversion controls.

The embedded Python worker decodes the source and runs Basic Pitch with CPU ONNX or an available CUDA provider. Fast Automatic uses the shorter-note decoder and spectral corroboration. High Accuracy Automatic compares the original and harmonically separated signals. Maximum Accuracy Automatic also uses predominant pitch from pYIN. Audible low-evidence passages trigger another pass over a lead-isolated window with context. Candidates from the lead pass are time-aligned and need support from the original spectrum or the predominant pitch track. A bounded per-mode, in-memory cache retains results for the last unchanged source.

Go searches all 12 transposition classes for three arrangement variants. The arrangement rank favors keeping the melody, preserving its intervals, leaving space between repeated attacks and limiting dense chords. Full Harmony rolls some inner voices when there is room before the next attack. The result is ranked on arrangement heuristics. A ranking or a neural activation is not a measured accuracy percentage. The same validated event list drives Windows MIDI playback and explicit AHK export.

## Additional models considered

- [MuScriptor](https://github.com/muscriptor/muscriptor) provides multi-instrument transcription. Its weights require a Hugging Face login and acceptance of CC BY-NC 4.0.
- [YourMT3+](https://github.com/mimbres/YourMT3) is a multi-track candidate with GPL-3.0 repository code. Its checkpoint and integration terms should be assessed independently before distribution.
- [Transkun V2](https://github.com/Yujia-Yan/Transkun) is a piano-specific model with a default checkpoint and MIT-licensed repository code.

These three models were reviewed at the documentation level. They were not installed, benchmarked or used for automatic routing. The released routing chooses among available DSP and pitch-estimation passes.
