#!/usr/bin/env python3
import json
import sounddevice as sd

def list_output_devices():
    devices = sd.query_devices()
    output_devices = []
    for idx, dev in enumerate(devices):
        if dev['max_output_channels'] > 0:
            # Try to make ALSA names more readable
            name = dev['name']
            hostapi = sd.query_hostapis()[dev['hostapi']]['name']
            if name.lower() in ("default", "sysdefault", "dmix"):
                readable = f"{name.upper()} ({hostapi})"
            else:
                readable = f"{name} ({hostapi})"
            output_devices.append({
                "id": idx,
                "name": readable,
                "max_output_channels": dev['max_output_channels'],
                "default_samplerate": dev['default_samplerate']
            })
    return output_devices

if __name__ == "__main__":
    outputs = list_output_devices()
    if not outputs:
        outputs = [{"id": None, "name": "No output devices found", "max_output_channels": 0}]
    with open("audio_devices.json", "w") as f:
        json.dump(outputs, f, indent=2)
    print(json.dumps(outputs, indent=2))
