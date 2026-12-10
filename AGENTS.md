# Working on CAZY Lyre

- Preserve existing MIDI, visual overlay, Hybrid, Song Generator, library, updater and Expert Mode behavior.
- Keep automatic audio conversion usable with default settings after a one-time audio-engine install.
- Keep transcription, arrangement and playback validation independently testable. Use a disposable folder for benchmark files and avoid checking in recordings.
- Update PROGRESS.md at an interruption or completed milestone. See TESTING.md before publishing through GitHub.
- Development playback tests must use an in-memory MIDI sink. Keep analysis, benchmark audio and model storage on G: or E: and keep workers below normal priority.
