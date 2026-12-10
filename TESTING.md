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

On Windows, point `CAZY_AUDIO_FIXTURES` at that directory and run `go test -count=1 -v -run TestAutomatic .`. The workflow test invokes the converter's import, click and result-handling code, checks all three modes, selects alternative previews when available and plays the recommendation through Windows MIDI. It bypasses the native file-picker dialog by supplying the selected path. The orchestral test verifies that weak passages trigger refinement and that re-converting an unchanged file uses the cached evidence. TestLocalConversionSamples can also run with the existing overlay, piano and focus fixtures in a disposable `CAZY_SAMPLE_DIR`.

After publishing, check that the ZIP and checksum are present in the GitHub release. Validate discoverability and staging with the previous updater before announcing the release.
