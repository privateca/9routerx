## Fixed

- fish-audio now declares the TTS endpoint explicitly, so the media
  handler no longer appends `/v1/audio/speech` to an endpoint that is
  already `/v1/tts`.

## Verification

- A guard test resolves the fish-audio TTS target through the handler's
  join rule and asserts it equals the configured `TTSURL`, and that the
  result does not contain `/tts/v1/audio/speech`. Before the config line
  the generic join produced exactly that doubled path.
