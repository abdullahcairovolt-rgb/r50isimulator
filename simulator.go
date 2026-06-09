package r50isimulator

import (
	"errors"
	"math"
)

// Earbuds represents the battery and power specifications of a wireless earbud set.
type Earbuds struct {
	CapacitymAh  float64 // Battery capacity of a single earbud in mAh (typically ~40-60 mAh)
	Voltage      float64 // Nominal voltage of the cells (typically 3.7V - 3.82V)
	PlaytimeANC  float64 // Base playtime in hours with ANC enabled at 50% volume (typically ~5-7 hours)
	PlaytimeNoANC float64 // Base playtime in hours with ANC disabled at 50% volume (typically ~7-10 hours)
}

// PlaytimeResult contains the estimated playtime and average power consumption.
type PlaytimeResult struct {
	PlaytimeHours float64 // Estimated battery life in hours
	PowerDrawWatts float64 // Average power draw in Watts
}

// EstimatePlaytime calculates the expected battery life based on volume level and ANC state.
// volumeLevel should be a value between 0.0 (mute) and 1.0 (100% volume).
func EstimatePlaytime(specs Earbuds, volumeLevel float64, ancEnabled bool) (PlaytimeResult, error) {
	if specs.CapacitymAh <= 0 || specs.Voltage <= 0 {
		return PlaytimeResult{}, errors.New("invalid battery specifications: capacity and voltage must be positive")
	}
	if volumeLevel < 0.0 || volumeLevel > 1.0 {
		return PlaytimeResult{}, errors.New("volume level must be between 0.0 and 1.0")
	}

	// 1. Calculate total energy of one earbud in Watt-hours
	energyWh := (specs.CapacitymAh * specs.Voltage) / 1000.0

	// 2. Determine base playtime at 50% volume
	var basePlaytime float64
	if ancEnabled {
		basePlaytime = specs.PlaytimeANC
	} else {
		basePlaytime = specs.PlaytimeNoANC
	}

	if basePlaytime <= 0 {
		return PlaytimeResult{}, errors.New("invalid base playtime specifications")
	}

	// 3. Apply volume adjustment factor.
	// Volume has a non-linear relationship with power draw.
	// We model power scaling exponentially: Power = BasePower * (volumeLevel / 0.5)^1.5.
	// Playtime is inversely proportional to power draw.
	volumeFactor := 1.0
	if volumeLevel != 0.5 {
		// Avoid division by zero at volumeLevel = 0
		if volumeLevel == 0.0 {
			volumeFactor = 0.1 // minimal idle power
		} else {
			volumeFactor = math.Pow(volumeLevel/0.5, 1.3)
		}
	}

	adjustedPlaytime := basePlaytime / volumeFactor
	averagePowerDraw := energyWh / adjustedPlaytime

	return PlaytimeResult{
		PlaytimeHours:  math.Round(adjustedPlaytime*100) / 100,
		PowerDrawWatts: math.Round(averagePowerDraw*10000) / 10000,
	}, nil
}

// EstimateChargeTime estimates the time in minutes needed to charge both earbuds in the case.
// casePowerWatts is the maximum power transferred by the charging case (usually around 1W - 2W).
func EstimateChargeTime(specs Earbuds, casePowerWatts float64, startSoc, targetSoc float64) (float64, error) {
	if specs.CapacitymAh <= 0 || specs.Voltage <= 0 {
		return 0, errors.New("invalid battery specifications")
	}
	if casePowerWatts <= 0 {
		return 0, errors.New("charging case power must be positive")
	}
	if startSoc < 0 || startSoc >= 1 || targetSoc <= 0 || targetSoc > 1 || startSoc >= targetSoc {
		return 0, errors.New("invalid state of charge parameters")
	}

	// Total energy of two earbuds in Watt-hours
	totalEnergyWh := 2.0 * (specs.CapacitymAh * specs.Voltage) / 1000.0

	// Net energy needed to transition from startSoc to targetSoc
	energyNeededWh := totalEnergyWh * (targetSoc - startSoc)

	// Earbuds charging is highly non-linear due to heat constraints and small cell sizes.
	// Efficiency decreases as State of Charge (SoC) increases, especially above 80% (0.8).
	// We compute average charging efficiency dynamically.
	efficiency := 0.85 // Base charging efficiency (15% loss)
	if targetSoc > 0.8 {
		// Reduce efficiency for the constant voltage phase (tapering phase)
		efficiency = 0.85 - (0.35 * (targetSoc - 0.8))
	}

	actualPowerWatts := casePowerWatts * efficiency
	hoursNeeded := energyNeededWh / actualPowerWatts
	minutesNeeded := hoursNeeded * 60.0

	// Add a fixed overhead for cell balancing if target is 100%
	if targetSoc == 1.0 {
		minutesNeeded += 10.0 // 10 minutes cell balancing phase
	}

	return math.Round(minutesNeeded*10) / 10, nil
}
