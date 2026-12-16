package analysis

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

func TestCSVDelimitersAndQuotes(t *testing.T) {
	cases := []struct {
		name, input, expected string
	}{
		{"comma", "\ufeff\"long, header\",value\r\n\"hello\nworld\",2\r\n", "hello\nworld"},
		{"semicolon", "\"header, with, commas\";value\n\"hello;world\";2,5\n", "hello;world"},
		{"tab", "first\tsecond\n\"hello\"\"world\"\t2\n", "hello\"world"},
		{"legacy CR", "first,second\rhello,2\r", "hello"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := Parse(t.Context(), []byte(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			if len(data.Headers) != 2 || len(data.Rows) != 1 || data.Rows[0][0] != tc.expected {
				t.Fatalf("unexpected dataset: %#v", data)
			}
		})
	}
}

func TestCSVRejectsInvalidInput(t *testing.T) {
	for name, input := range map[string]string{
		"invalid UTF-8": "a\n\xff",
		"duplicate":     "a,a\nx,y",
		"ragged":        "a,b\nx",
		"unclosed":      "a\n\"x",
		"empty":         "a,b\n,",
		"wide record":   "a\n" + strings.Repeat(",", maxRecordBytes+1),
	} {
		t.Run(name, func(t *testing.T) {
			var invalid InputError
			if _, err := Parse(t.Context(), []byte(input)); !errors.As(err, &invalid) {
				t.Fatalf("expected input error, got %v", err)
			}
		})
	}
}

func TestStatisticsMissingOutliersAndPairwiseCorrelation(t *testing.T) {
	data, err := Parse(t.Context(), []byte("x;y;constant;label\n1;2;3;a\n2;4;3;b\n3;;3;a\n4;8;3;b\n100;200;3;a\n"))
	if err != nil {
		t.Fatal(err)
	}
	report, err := Analyze(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	x, y := report.Columns[0], report.Columns[1]
	if report.Rows != 5 || report.Missing != 1 || report.Outliers != 2 ||
		*x.Mean != 22 || *x.Median != 3 || y.Missing != 1 || report.Columns[3].Unique != 2 ||
		report.Columns[3].Numeric {
		t.Fatalf("unexpected stats: %#v", report)
	}
	count := 0
	for _, bin := range x.Histogram {
		count += bin
	}
	if count != 5 || math.Abs(*report.Correlations[0].Values[1].Value-1) > 1e-12 ||
		report.Correlations[1].Values[2].Value != nil {
		t.Fatalf("unexpected distribution or correlation: %v %v", x.Histogram, report.Correlations)
	}
}

func TestExtremeNumbersAndCancellation(t *testing.T) {
	data := Dataset{Headers: []string{"x"}, Rows: [][]string{{"-1.79e308"}, {"1.79e308"}}}
	report, err := Analyze(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := json.Marshal(report); err != nil {
		t.Fatal(err)
	}
	if *report.Columns[0].Median != 0 || *report.Columns[0].Mean != 0 {
		t.Fatalf("unexpected statistics: %#v", report.Columns[0])
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Analyze(ctx, data); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestDelimiterDetectionUsesDataRows(t *testing.T) {
	input := "Name;Revenue, RUB\nKazan;200\nSamara;400\n"
	data, err := Parse(t.Context(), []byte(input))
	if err != nil || data.Delimiter != Semicolon || data.Headers[1] != "Revenue, RUB" || data.Rows[1][1] != "400" {
		t.Fatalf("delimiter detection failed: %#v, %v", data, err)
	}
	data, err = ParseWithDelimiter(t.Context(), []byte("first;column,value\nKazan,12\n"), Comma)
	if err != nil || data.Delimiter != Comma || data.Headers[0] != "first;column" {
		t.Fatalf("explicit delimiter failed: %#v, %v", data, err)
	}
}
