# Sweeprec

A tool that performs a frequency sweep on connected headphones and records the amplitude of the sound the connected microphone receives at each frequency.

## Installation

Note: Requires PortAudio installed on system. Only tested on macOS.

Sweeprec is easy to install. Presuming you already have Go installed:

```bash
go install github.com/iannl/sweeprec@latest
```

This should install Sweeprec into your $PATH. Sweeprec can also be built from source, allowing more control over configuration for experienced users.

## Configuration Constants

sampleRate - audio sample rate (default: 48,000 Hz)
frames - PortAudio buffer frames per callback (default: 256)
samples - number of samples collected per frequency (default: 1<<14)
freqs - number of frequency steps in the sweep (default: 100 Hz)
minHz / maxHz - sweep range (default: 100 Hz to 10,000 Hz)
trials - number of repeated trials to average (default: 5)

## How it works

Sweeprec sweeps a frequency range, playing sine waves on the left speaker of a connected pair of headphones. It then measures the amplitude received by the headphones' microphone. It computes the amplitude using the Goertzel algorithm. The first and last quarters of the collected samples are trimmed to reduce transient effects between frequencies. The amplitude is then recorded and written to results.json in this format:

```json
{ "trials": [ [ {"freq":100,"amplitude":0.0012}, {"freq":200,"amplitude":0.0023}, ... ], [ {"freq":100,"amplitude":0.0011}, {"freq":200,"amplitude":0.0025}, ... ], ... ], "averages": [ {"freq":100,"amplitude":0.00115}, {"freq":200,"amplitude":0.0024}, ... ] }
```

## Why?

Sweeprec can be used to determine how different media affect the amplitude of sound waves at various frequencies. Running the program with different materials placed between the headphones' speaker and microphone allows for comparison of data to identify trends.
