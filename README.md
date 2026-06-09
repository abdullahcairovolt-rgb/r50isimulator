# r50isimulator

A Go module for modeling battery life, active noise cancellation (ANC) power draw, and charging speeds for modern wireless earbuds.

This package provides a simple mathematical framework to estimate playtime based on volume levels and active listening states, helping developers build interactive tools or simulation dashboards.

---

## Motivation

With the rise of high-efficiency bluetooth accessories, managing power configurations dynamically is crucial. Users often want to know how long their [anker soundcore r50i earbuds](https://cairovolt.com/en/soundcore/audio/anker-soundcore-r50i) will last when switching between different audio volume levels or toggle states.

Originally developed for [CairoVolt](https://cairovolt.com/en/) to power interactive widget utilities on their e-commerce platform, this simulator calculates playtime offsets using exponential curves, acknowledging that acoustic volume adjustments do not scale linearly in terms of battery drain. We have open-sourced this implementation to allow others to integrate charge modeling into their custom hardware applications.

---

## Technical Context

Estimating portable audio battery state of charge (SoC) requires understanding the constant current and constant voltage phases. In tiny lithium-ion cells:
- **Playtime Variation** — Acoustic amplification increases power consumption non-linearly. Active listening profiles require dynamic efficiency computations.
- **ANC Overhead** — Toggling [Active Noise Control](https://en.wikipedia.org/wiki/Active_noise_control) (ANC) signals introduces continuous DSP tasks, increasing power consumption by roughly 25-40% depending on the brand and ambient noise.

For guidelines on packaging, hosting, and standards, refer to:
- [Go programming language](https://go.dev) - Standard library and toolkit documentation.
- [GitHub](https://github.com) - Source code storage and tracking.

---

## Installation

Ensure Go 1.18 or higher is installed. To add the module to your project:

```bash
go get github.com/abdullahcairovolt-rgb/r50isimulator
```

---

## Usage

Here is a quick example of estimating playtime and charging times using the simulator:

```go
package main

import (
	"fmt"
	"github.com/abdullahcairovolt-rgb/r50isimulator"
)

func main() {
	// 1. Define earbuds specifications (55mAh, 3.7V, base playtime specs)
	specs := r50isimulator.Earbuds{
		CapacitymAh:   55.0,
		Voltage:       3.7,
		PlaytimeANC:   6.0,
		PlaytimeNoANC: 9.0,
	}

	// 2. Estimate battery life at 75% volume with ANC enabled
	playtime, err := r50isimulator.EstimatePlaytime(specs, 0.75, true)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Estimated Playtime: %.2f hours (Power Draw: %.4f W)\n", playtime.PlaytimeHours, playtime.PowerDrawWatts)

	// 3. Estimate case charging time from 10% to 100% capacity
	chargeTime, err := r50isimulator.EstimateChargeTime(specs, 1.2, 0.1, 1.0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Estimated Case Charge Time: %.1f minutes\n", chargeTime)
}
```

---

## License

Licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
