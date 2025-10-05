package main

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/gordonklaus/portaudio"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func init() {
	check(portaudio.Initialize())
}

func getDefaultStreamParams() portaudio.StreamParameters {
	// frame is the set of sample, eg containing loudness of signal in one time
	// frame = [left, right]
	// left, right - data of loudness
	defaultOutputDev, err := portaudio.DefaultOutputDevice()
	check(err)

	streamDeviceParameter := portaudio.StreamDeviceParameters{
		Device: defaultOutputDev,
		// 2 - stereo, 1 - mono, <2 - custom
		// how much separate outputs
		Channels: 2,
		// delay of writing
		Latency: 100 * time.Millisecond,
	}

	return portaudio.StreamParameters{
		Output: streamDeviceParameter,
		// how much frames plays in a second
		SampleRate: 48000.0,
		// how much frame in one callback
		// How many frames are sent to audio device at once
		FramesPerBuffer: 256,
		Flags:           portaudio.NoFlag,
	}
}

func main() {
	fmt.Println("------------ Starting PortAudio device --------------")
	defer func() {
		check(portaudio.Terminate())
	}()

	// List devices
	devices, err := portaudio.Devices()
	check(err)
	for i, d := range devices {
		if d.MaxOutputChannels > 0 {
			fmt.Printf("[%d] %s (Max channels: %d, Default SR: %.0f)\n", i, d.Name, d.MaxOutputChannels, d.DefaultSampleRate)
		}
	}

	// Show default devices
	deviceOutput, err := portaudio.DefaultOutputDevice()
	check(err)
	fmt.Printf("\nDefault Output: %s (index: %d)\n", deviceOutput.Name, deviceOutput.Index)

	deviceInput, err := portaudio.DefaultInputDevice()
	check(err)
	fmt.Printf("Default Input: %s (index: %d)\n", deviceInput.Name, deviceInput.Index)

	// Open stream
	params := getDefaultStreamParams()
	stream, err := portaudio.OpenStream(params, callbackStream)
	check(err)

	fmt.Println("\nStream opened successfully.")
	check(stream.Start())
	time.Sleep(10 * time.Second)
	check(stream.Stop())
	check(stream.Close())

	fmt.Println("Stream closed. Exiting.")
}

var phase float64

func callbackStream(in []float32, out []float32, timeInfo portaudio.StreamCallbackTimeInfo, flags portaudio.StreamCallbackFlags) {
	delta := 2 * math.Pi * 440.0 / 48000.0

	// Print timeInfo and flags every callback
	fmt.Printf("DAC time: %.6f  Current: %.6f  Flags: %v\n", timeInfo.OutputBufferDacTime, timeInfo.CurrentTime, flags)

	// Fill the output buffer with a sine wave
	for i := range out {
		out[i] = float32(math.Sin(phase))
		phase += delta
		if phase > 2*math.Pi {
			phase -= 2 * math.Pi
		}
	}
}
