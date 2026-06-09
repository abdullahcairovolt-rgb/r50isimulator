package r50isimulator

import (
	"math"
	"testing"
)

func TestEstimatePlaytime(t *testing.T) {
	// Mock specifications similar to Soundcore R50i specs (55mAh, 3.7V, 6h ANC, 9h No ANC)
	r50iSpecs := Earbuds{
		CapacitymAh:   55.0,
		Voltage:       3.7,
		PlaytimeANC:   6.0,
		PlaytimeNoANC: 9.0,
	}

	// 1. Test base calculation at 50% volume (volumeFactor = 1.0)
	result, err := EstimatePlaytime(r50iSpecs, 0.5, true)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if math.Abs(result.PlaytimeHours-6.0) > 0.05 {
		t.Errorf("Expected ~6 hours playtime at 50%% volume, got %f", result.PlaytimeHours)
	}

	// 2. Test higher volume (should reduce playtime)
	resultHigh, err := EstimatePlaytime(r50iSpecs, 0.8, true)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if resultHigh.PlaytimeHours >= result.PlaytimeHours {
		t.Errorf("Playtime at 80%% volume should be less than 50%% volume, got %f vs %f", resultHigh.PlaytimeHours, result.PlaytimeHours)
	}

	// 3. Test invalid input
	_, err = EstimatePlaytime(r50iSpecs, 1.5, false)
	if err == nil {
		t.Error("Expected error for volume level > 1.0, got nil")
	}
}

func TestEstimateChargeTime(t *testing.T) {
	r50iSpecs := Earbuds{
		CapacitymAh:   55.0,
		Voltage:       3.7,
		PlaytimeANC:   6.0,
		PlaytimeNoANC: 9.0,
	}

	// Estimate charge time from 10% to 80% (fast charge phase)
	minutes, err := EstimateChargeTime(r50iSpecs, 1.2, 0.1, 0.8)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if minutes <= 0 {
		t.Errorf("Expected charge time to be positive, got %f", minutes)
	}

	// Test error conditions
	_, err = EstimateChargeTime(r50iSpecs, 1.2, 0.8, 0.5)
	if err == nil {
		t.Error("Expected error for targetSoc < startSoc, got nil")
	}
}
