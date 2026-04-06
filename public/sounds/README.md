# Sound Files for Grafana Notifications

This directory contains sound files used for Grafana sound notifications.

## Required Files

- `alert.wav` - Sound for alerting state (urgent, attention-grabbing)
- `success.wav` - Sound for ok state (pleasant, positive)
- `warning.wav` - Sound for pending/no_data states (attention-grabbing but less urgent)
- `notification.wav` - Default notification sound (gentle, general purpose)

## File Format

- **Format**: WAV (recommended), MP3, OGG, or M4A
- **Duration**: 0.5-2 seconds recommended
- **Quality**: 44.1kHz, 16-bit recommended
- **Volume**: Normalized to prevent clipping

## Creating Sound Files

You can create sound files using:

1. **Audio editing software** (Audacity, Adobe Audition, etc.)
2. **Online tone generators**
3. **Text-to-speech tools**
4. **Recording your own sounds**

## Testing

To test if your sound files work:

1. Start Grafana
2. Open browser console
3. Run: `fetch('/api/sound-notifications/test', {method: 'POST'}).then(r => r.json()).then(console.log)`
4. You should hear the sound and see a response in the console

## Current Files

The placeholder files in this directory are empty. Replace them with actual audio files for the sound notifications to work properly.




