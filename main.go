/*

Sweeprec - Perform frequency sweeps and collect data. No configuration needed.
Copyright (c) 2026 iannl

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

*/

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"sort"

	"github.com/gordonklaus/portaudio"
	"github.com/schollz/progressbar/v3"
)

const (
	sampleRate = 48000
	frames     = 256
	samples    = 1 << 14
	freqs      = 100
	minHz      = 100
	maxHz      = 10000
	trials     = 5
)

type Result struct {
	Freq      float64 `json:"freq"`
	Amplitude float64 `json:"amplitude"`
}

type Output struct {
	Trials   [][]Result `json:"trials"`
	Averages []Result   `json:"averages"`
}

func goertzel(samples []float32, targetFreq float64) float64 {
	n := float64(len(samples))
	k := int(0.5 + (n*targetFreq)/sampleRate)
	omega := (2.0 * math.Pi * float64(k)) / n
	sine := math.Sin(omega)
	cosine := math.Cos(omega)
	coeff := 2.0 * cosine

	var q0, q1, q2 float64
	for _, s := range samples {
		q0 = coeff*q1 - q2 + float64(s)
		q2 = q1
		q1 = q0
	}

	real := q1 - q2*cosine
	imag := q2 * sine
	return math.Sqrt(real*real + imag*imag)
}

func main() {
	portaudio.Initialize()
	defer portaudio.Terminate()

	testFreqs := make([]float64, freqs)
	step := float64(maxHz-minHz) / float64(freqs-1)

	for i := 0; i < freqs; i++ {
		testFreqs[i] = float64(minHz) + float64(i)*step
	}

	allTrials := make([][]Result, 0, trials)

	totalSteps := trials * freqs
	bar := progressbar.NewOptions(totalSteps)

	for t := 0; t < trials; t++ {
		micChan := make(chan []float32, samples)

		var currentFreq float64
		var phase float64

		stream, err := portaudio.OpenDefaultStream(1, 2, sampleRate, frames,
			func(in, out []float32) {
				for i := 0; i < len(out); i += 2 {
					sample := float32(math.Sin(phase))
					out[i] = sample
					out[i+1] = 0
					phase += 2 * math.Pi * currentFreq / sampleRate
				}

				buf := make([]float32, len(in))
				copy(buf, in)
				micChan <- buf
			})
		if err != nil {
			log.Fatal(err)
		}
		defer stream.Close()

		if err := stream.Start(); err != nil {
			log.Fatal(err)
		}

		var results []Result

		for _, f := range testFreqs {
			currentFreq = f
			phase = 0

			var collected []float32
			for len(collected) < samples {
				frame := <-micChan
				collected = append(collected, frame...)
			}

			remove := samples / 4
			if len(collected) > 2*remove {
				collected = collected[remove : len(collected)-remove]
			}

			amp := goertzel(collected, f) * 2 / float64(len(collected))
			amp = amp / math.Sqrt(2)

			results = append(results, Result{Freq: f, Amplitude: amp})

			bar.Add(1)
		}

		if err := stream.Stop(); err != nil {
			log.Fatal(err)
		}

		sort.Slice(results, func(i, j int) bool {
			return results[i].Freq < results[j].Freq
		})

		allTrials = append(allTrials, results)
	}

	averages := make([]Result, len(testFreqs))
	for i := range testFreqs {
		sum := 0.0
		for t := 0; t < trials; t++ {
			sum += allTrials[t][i].Amplitude
		}
		averages[i] = Result{
			Freq:      testFreqs[i],
			Amplitude: sum / float64(trials),
		}
	}

	output := Output{
		Trials:   allTrials,
		Averages: averages,
	}

	file, err := os.Create("results.json")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	if err := enc.Encode(output); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Saved results.json")
}
