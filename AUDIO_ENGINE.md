# Audio transcription in CAZY Lyre 3.15

Import an audio file in Lyre Converter, select a profile in Source Options, then select **Prepare Preview**. Audio-only video detection uses the same engine. **Edit Preview** opens the timed Windsong notes. Change a timestamp or key, add or remove a line, then apply the edits to playback and AHK export.

| Profile | Processing |
|---|---|
| Fast | One Basic Pitch pass with the original note detection thresholds, plus estimated tempo and key |
| Balanced | Adds a shorter-note decoder and checks candidate pitches against an FFT spectrum. Reconciles duplicate notes and suppresses likely harmonics |
| High Accuracy | Adds harmonic/percussive separation, a second polyphonic pass on the harmonic signal, and local tempo estimation for longer clips |
| Maximum Accuracy | Adds bounded pYIN fundamental tracking to corroborate notes proposed by the second pass |

Decoding runs locally at 22.05 kHz. Lead and backing focus reuse the existing repetition-based separator. The polyphonic pass returns attacks, end times, MIDI pitches and model activations. The harmonic and fundamental checks can corroborate weak candidates. Confidence is an activation-based estimate. Timing stays in milliseconds through the existing range and key mapping, chord limits, and AHK export. Beat estimates do not quantize the song. Detected sustain stays in the source transcription. The Windsong Lyre export plays attacks with the game's existing volume and note-length behavior.

The audio engine prefers ONNX Runtime. It can select CUDA when the installed runtime exposes it. The stock installation and the RTX 4080 test system used CPU ONNX. Audio setup provides an FFmpeg decoder for formats the Python decoder cannot open. Existing video-engine FFmpeg can also be reused.

## Technology choices

- [Spotify Basic Pitch](https://engineering.atspotify.com/2022/6/meet-basic-pitch) provides polyphonic pitch, onset and frame activation in one model. The legacy decoder is the benchmark baseline and ships as the Fast profile.
- [librosa](https://librosa.org/doc/main/generated/librosa.pyin.html) supplies FFT support, beat estimation, harmonic/percussive separation and pYIN. pYIN tracks the predominant frequency, so it corroborates suspected notes in Maximum Accuracy.
- [CREPE](https://github.com/marl/crepe) and [Essentia PredominantPitchMelodia](https://essentia.upf.edu/reference/std_PredominantPitchMelodia.html) were reviewed as predominant-pitch candidates. They were not installed or benchmarked in this release. A separate CQT frontend was not needed for the downstream spectral check.
- [Demucs](https://github.com/facebookresearch/demucs) was reviewed for vocal, bass, drum and accompaniment stems. Its archived upstream, separate model downloads, and runtime footprint make it a candidate for a separate stem benchmark. The shipped separation is harmonic/percussive and lead/backing focus.

## Benchmark

Run `python scripts/benchmark_audio.py <scratch-directory> --real` in the audio engine Python environment. The fixture generator encodes six known-note arrangements as MP3. Styles cover piano, orchestral, anime-style, rap backing, electronic, and complex instrumental. A detection matches the annotated pitch to within 50 cents and its onset to within 50 ms. The recording option separately runs [five public librosa examples](https://librosa.org/doc/dev/recordings.html) re-encoded as MP3. Those clips are smoke tests because they lack a shared note-level reference.

| Profile | Precision | Recall | False notes | Missed notes |
|---|---:|---:|---:|---:|
| 3.13.1 detector | 66.5% | 90.4% | 104 | 22 |
| Balanced | 80.5% | 94.3% | 52 | 13 |
| High Accuracy | 80.7% | 95.2% | 52 | 11 |
| Maximum Accuracy | 80.7% | 95.6% | 52 | 10 |

Mean onset error across the six fixture means was about 6.5 ms for the baseline and 5.6 ms for Balanced. Mean inter-attack interval error dropped from about 9.4 to 8.1 ms. Matched pitch, onset and offset counts were 184 and 191 respectively. Balanced warmed processing took approximately 0.16–0.17 s per ten-second fixture versus about 0.07–0.08 s for the legacy detector with its model already loaded. These timings exclude Python and model startup. Rap backing and complex instrumental had more missed notes in Balanced. Fast remains available for the legacy detection behavior.
