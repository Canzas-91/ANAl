package analysis

import (
	"context"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	binCount          = 14
	maxCorrelationOps = 40_000_000
)

type Column struct {
	Name      string         `json:"name"`
	Index     int            `json:"index"`
	Numeric   bool           `json:"numeric"`
	Missing   int            `json:"missing"`
	Unique    int            `json:"unique"`
	Mean      *float64       `json:"mean"`
	Median    *float64       `json:"median"`
	Min       *float64       `json:"min"`
	Max       *float64       `json:"max"`
	Outliers  int            `json:"outliers"`
	Histogram *[binCount]int `json:"histogram,omitempty"`
}

type Correlation struct {
	Column string            `json:"column"`
	Values []CorrelationCell `json:"values"`
}

type CorrelationCell struct {
	Column string   `json:"column"`
	Value  *float64 `json:"value"`
}

type Report struct {
	Rows         int           `json:"rows"`
	Columns      []Column      `json:"columns"`
	Missing      int           `json:"missing"`
	Outliers     int           `json:"outliers"`
	Correlations []Correlation `json:"correlations"`
}

type numericColumn struct {
	name   string
	values []float64
}

func Analyze(ctx context.Context, data Dataset) (Report, error) {
	report := Report{Rows: len(data.Rows), Columns: make([]Column, 0, len(data.Headers))}
	numbers := make([]numericColumn, 0, len(data.Headers))
	for i, name := range data.Headers {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		column, values := summarize(data.Rows, i, name)
		report.Columns = append(report.Columns, column)
		report.Missing += column.Missing
		report.Outliers += column.Outliers
		if column.Numeric {
			numbers = append(numbers, numericColumn{name, values})
		}
	}
	n := len(numbers)
	if int64(n)*int64(n+1)/2*int64(len(data.Rows)) > maxCorrelationOps {
		return Report{}, InputError("CSV слишком велик для расчёта всех корреляций. Уменьшите число строк или числовых столбцов.")
	}
	report.Correlations = make([]Correlation, n)
	for i, column := range numbers {
		result := Correlation{Column: column.name, Values: make([]CorrelationCell, n)}
		for j, other := range numbers {
			if err := ctx.Err(); err != nil {
				return Report{}, err
			}
			var r *float64
			if j < i {
				r = report.Correlations[j].Values[i].Value
			} else {
				r = pearson(column.values, other.values)
			}
			result.Values[j] = CorrelationCell{Column: other.name, Value: r}
		}
		report.Correlations[i] = result
	}
	return report, nil
}

func summarize(rows [][]string, index int, name string) (Column, []float64) {
	column := Column{Name: name, Index: index}
	parsed := make(map[string]float64)
	numeric := true
	for _, row := range rows {
		value := row[index]
		if value == "" {
			column.Missing++
			continue
		}
		if _, seen := parsed[value]; seen {
			continue
		}
		if !numeric {
			parsed[value] = 0
			continue
		}
		number, ok := decimal(value)
		parsed[value] = number
		numeric = ok
	}
	column.Unique = len(parsed)
	if !numeric || len(parsed) == 0 {
		return column, nil
	}

	column.Numeric = true
	paired := make([]float64, len(rows))
	sorted := make([]float64, 0, len(rows)-column.Missing)
	for i, row := range rows {
		if row[index] == "" {
			paired[i] = math.NaN()
			continue
		}
		value := parsed[row[index]]
		paired[i] = value
		sorted = append(sorted, value)
	}
	slices.Sort(sorted)
	minimum, maximum := sorted[0], sorted[len(sorted)-1]
	column.Min, column.Max = &minimum, &maximum
	column.Median = numberPtr(quantile(sorted, .5))
	column.Histogram = new([binCount]int)
	scale := math.Max(math.Abs(minimum), math.Abs(maximum))
	if scale == 0 {
		scale = 1
	}
	for i, value := range paired {
		paired[i] = value / scale
	}
	lo, hi := minimum/scale, maximum/scale
	q1, q3 := quantile(sorted, .25)/scale, quantile(sorted, .75)/scale
	lower, upper := q1-1.5*(q3-q1), q3+1.5*(q3-q1)
	mean := 0.0
	for i, value := range sorted {
		scaled := value / scale
		mean += (scaled - mean) / float64(i+1)
		if scaled < lower || scaled > upper {
			column.Outliers++
		}
		bin := 0
		if hi > lo {
			bin = min(binCount-1, int((scaled-lo)/(hi-lo)*binCount))
		}
		column.Histogram[bin]++
	}
	column.Mean = numberPtr(math.Max(lo, math.Min(hi, mean)) * scale)
	return column, paired
}

var decimalPattern = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

func decimal(s string) (float64, bool) {
	s = strings.Replace(s, ",", ".", 1)
	if !decimalPattern.MatchString(s) {
		return 0, false
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil && !math.IsInf(n, 0)
}

func quantile(sorted []float64, p float64) float64 {
	position := float64(len(sorted)-1) * p
	i := int(position)
	fraction := position - float64(i)
	if fraction == 0 {
		return sorted[i]
	}
	a, b := sorted[i], sorted[i+1]
	if math.Signbit(a) == math.Signbit(b) {
		return a + (b-a)*fraction
	}
	return a*(1-fraction) + b*fraction
}

func pearson(a, b []float64) *float64 {
	var count int
	var meanA, meanB, varianceA, varianceB, covariance float64
	for i, x := range a {
		y := b[i]
		if math.IsNaN(x) || math.IsNaN(y) {
			continue
		}
		count++
		dx, dy := x-meanA, y-meanB
		meanA += dx / float64(count)
		meanB += dy / float64(count)
		varianceA += dx * (x - meanA)
		varianceB += dy * (y - meanB)
		covariance += dx * (y - meanB)
	}
	if count < 2 || varianceA <= 0 || varianceB <= 0 {
		return nil
	}
	value := (covariance / math.Sqrt(varianceA)) / math.Sqrt(varianceB)
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return nil
	}
	return numberPtr(math.Max(-1, math.Min(1, value)))
}

func numberPtr(value float64) *float64 { return &value }
