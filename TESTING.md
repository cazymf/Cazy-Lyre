# Testing CAZY Lyre

Set `GO111MODULE=off` and run `go test -count=1 ./...`. Cross-compile the portable tests for Linux when changing Windows integration. Build the Windows executable and check that the release descriptor version matches the app version.

Run `python scripts/benchmark_audio.py <scratch-directory> --real --automatic` in the installed audio engine to compare 3.15 profiles against their automatic counterparts on known-note MP3s. Public recordings also run as smoke tests. They lack a note-level reference. Keep the resulting audio and JSON outside the source checkout.

Results on six annotated MP3 fixtures:

| Baseline → automatic mode | False notes | Missed notes |
|---|---:|---:|
| Balanced → Fast Automatic | 52 → 53 | 13 → 11 |
| High → High Accuracy Automatic | 52 → 53 | 11 → 9 |
| Maximum → Maximum Accuracy Automatic | 52 → 53 | 10 → 8 |

These are raw transcription counts from known-note fixtures. The arrangement tests separately validate playback, transposition, timing, chord rolls and candidate ranking.

On Windows, put temporary data and benchmark captures on G: or E:, set `TEMP` and `TMP` to that drive, point `CAZY_AUDIO_FIXTURES` at the fixture directory and run `go test -count=1 -v -run 'TestAutomatic|TestIndependentPlayback' .`. The workflow test invokes the converter's import, click and result-handling code and selects alternative previews when available. Its offline MIDI sink verifies pitches, attack and release, deadline spacing, and the Play result without using a system MIDI device. It supplies the selected path directly to bypass the native file-picker dialog. The orchestral test checks weak-passage refinement, review history and persistent cache reuse. TestLocalConversionSamples can also run with the existing overlay, piano and focus fixtures in a disposable `CAZY_SAMPLE_DIR`.

For the deeper-review comparison, run `python scripts/benchmark_audio.py <scratch-directory> --deep`. It reports reviewed sections and accepted additions separately from pitch, timing, recall and precision measurements.

On the six annotated MP3 fixtures, Maximum Accuracy and the three deeper modes each produced 53 false notes and 8 missed notes. Each deeper mode reviewed ten entries across those fixtures and accepted zero changes. The default remains High Accuracy Automatic. Run `python scripts/test_review.py` for an offline positive-control check that the judge can accept a known pitch and reject duplicate, unsupported and octave-disputed proposals.

After publishing, check that the ZIP and checksum are present in the GitHub release. Validate discoverability and staging with the previous updater before announcing the release.
