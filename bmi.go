package main

import (
	"errors"
	"fmt"
	"math"
)

// Accepted input bounds keep typos from producing nonsense reports.
const (
	minKilograms       = 20.0
	maxKilograms       = 500.0
	minCentimetres     = 50.0
	maxCentimetres     = 250.0
	poundsPerKilogram  = 2.2046226218
	centimetresPerInch = 2.54
)

// ErrOutOfRange marks measurements outside the supported bounds.
var ErrOutOfRange = errors.New("measurement out of range")

// Measurement is a body weight normalised to metric units.
type Measurement struct {
	Kilograms   float64
	Centimetres float64
}

// FromMetric validates metric input and returns a Measurement.
func FromMetric(kg, cm float64) (Measurement, error) {
	if kg < minKilograms || kg > maxKilograms {
		return Measurement{}, fmt.Errorf("weight %g kg: %w", kg, ErrOutOfRange)
	}
	if cm < minCentimetres || cm > maxCentimetres {
		return Measurement{}, fmt.Errorf("height %g cm: %w", cm, ErrOutOfRange)
	}
	return Measurement{Kilograms: kg, Centimetres: cm}, nil
}

// FromImperial converts pounds and inches, then validates the result.
func FromImperial(pounds, inches float64) (Measurement, error) {
	return FromMetric(pounds/poundsPerKilogram, inches*centimetresPerInch)
}

// BMI returns kilograms divided by squared height in metres.
func (m Measurement) BMI() float64 {
	height := m.Centimetres / 100
	return m.Kilograms / (height * height)
}

// Category maps a BMI value to the standard four-band label.
func Category(bmi float64) string {
	switch {
	case bmi < 18.5:
		return "underweight"
	case bmi < 25:
		return "normal"
	case bmi < 30:
		return "overweight"
	default:
		return "obese"
	}
}

// Report is the printable shape of a measurement.
type Report struct {
	BMI         float64 `json:"bmi"`
	Category    string  `json:"category"`
	Kilograms   float64 `json:"kg"`
	Centimetres float64 `json:"cm"`
}

// Report rounds the numbers and attaches the category label.
func (m Measurement) Report() Report {
	raw := m.BMI()
	return Report{
		BMI:         round2(raw),
		Category:    Category(raw),
		Kilograms:   round2(m.Kilograms),
		Centimetres: round2(m.Centimetres),
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
