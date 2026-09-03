package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFromMetricBounds(t *testing.T) {
	if _, err := FromMetric(70, 175); err != nil {
		t.Fatalf("valid input rejected: %v", err)
	}
	if _, err := FromMetric(5, 175); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("want ErrOutOfRange for light weight, got %v", err)
	}
	if _, err := FromMetric(70, 400); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("want ErrOutOfRange for tall height, got %v", err)
	}
}

func TestFromImperial(t *testing.T) {
	m, err := FromImperial(154, 70)
	if err != nil {
		t.Fatalf("conversion failed: %v", err)
	}
	if got := Category(m.BMI()); got != "normal" {
		t.Fatalf("want normal, got %s", got)
	}
}

func TestBMI(t *testing.T) {
	m, err := FromMetric(70, 175)
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	if got := m.BMI(); got < 22.8 || got > 22.9 {
		t.Fatalf("unexpected bmi %f", got)
	}
}

func TestCategory(t *testing.T) {
	cases := []struct {
		bmi  float64
		want string
	}{
		{17.0, "underweight"},
		{18.5, "normal"},
		{24.9, "normal"},
		{25.0, "overweight"},
		{29.9, "overweight"},
		{30.0, "obese"},
	}
	for _, tc := range cases {
		if got := Category(tc.bmi); got != tc.want {
			t.Errorf("bmi %v: want %s, got %s", tc.bmi, tc.want, got)
		}
	}
}

func TestReportRounds(t *testing.T) {
	m, err := FromMetric(70, 175)
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	report := m.Report()
	if report.BMI != 22.86 {
		t.Fatalf("want 22.86, got %v", report.BMI)
	}
	if report.Category != "normal" {
		t.Fatalf("want normal, got %s", report.Category)
	}
}

func TestRunJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"--kg", "70", "--cm", "175", "--json"}, &out, &errOut); err != nil {
		t.Fatalf("run failed: %v", err)
	}
	var report Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if report.Category != "normal" {
		t.Fatalf("want normal, got %s", report.Category)
	}
}

func TestRunRejectsPartialInput(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run([]string{"--kg", "70"}, &out, &errOut)
	if err == nil {
		t.Fatal("expected an error for partial metric input")
	}
	if !strings.Contains(err.Error(), "--cm") {
		t.Fatalf("error should name the missing flag: %v", err)
	}
}

func TestBMIHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	bmiHandler(rec, httptest.NewRequest(http.MethodGet, "/bmi?lb=154&in=70", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	var report Report
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if report.Category != "normal" {
		t.Fatalf("want normal, got %s", report.Category)
	}
}
