package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

func serve(addr string, out io.Writer) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/bmi", bmiHandler)
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Fprintf(out, "listening on %s\n", addr)
	return srv.ListenAndServe()
}

func bmiHandler(w http.ResponseWriter, r *http.Request) {
	m, err := queryMeasurement(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(m.Report()); err != nil {
		return
	}
}

func queryMeasurement(r *http.Request) (Measurement, error) {
	q := r.URL.Query()

	number := func(key string) (float64, bool, error) {
		raw := q.Get(key)
		if raw == "" {
			return 0, false, nil
		}
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return 0, false, fmt.Errorf("bad %s value %q", key, raw)
		}
		return v, true, nil
	}

	kg, hasKG, err := number("kg")
	if err != nil {
		return Measurement{}, err
	}
	cm, hasCM, err := number("cm")
	if err != nil {
		return Measurement{}, err
	}
	lb, hasLB, err := number("lb")
	if err != nil {
		return Measurement{}, err
	}
	in, hasIN, err := number("in")
	if err != nil {
		return Measurement{}, err
	}

	switch {
	case hasKG || hasCM:
		return FromMetric(kg, cm)
	case hasLB || hasIN:
		return FromImperial(lb, in)
	default:
		return Measurement{}, fmt.Errorf("supply kg and cm, or lb and in")
	}
}
