package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "bmi:", err)
		os.Exit(2)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("bmi", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		kg      = fs.Float64("kg", 0, "weight in kilograms")
		cm      = fs.Float64("cm", 0, "height in centimetres")
		lb      = fs.Float64("lb", 0, "weight in pounds")
		inches  = fs.Float64("in", 0, "height in inches")
		asJSON  = fs.Bool("json", false, "print the report as JSON")
		serveOn = fs.String("serve", "", "listen address for the HTTP reporter")
	)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *serveOn != "" {
		return serve(*serveOn, stdout)
	}

	m, err := measurement(*kg, *cm, *lb, *inches)
	if err != nil {
		return err
	}
	report := m.Report()

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	_, err = fmt.Fprintf(stdout, "BMI %.1f (%s)\n", report.BMI, report.Category)
	return err
}

func measurement(kg, cm, lb, inches float64) (Measurement, error) {
	switch {
	case kg > 0 || cm > 0:
		if kg <= 0 || cm <= 0 {
			return Measurement{}, errors.New("metric mode needs both --kg and --cm")
		}
		return FromMetric(kg, cm)
	case lb > 0 || inches > 0:
		if lb <= 0 || inches <= 0 {
			return Measurement{}, errors.New("imperial mode needs both --lb and --in")
		}
		return FromImperial(lb, inches)
	default:
		return Measurement{}, errors.New("provide --kg/--cm or --lb/--in")
	}
}
