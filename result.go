package main

import (
	"fmt"
	"sort"
	"strings"
)

// Result holds the final aggregated stats for a station
type Result struct {
	Name string
	Min  float64
	Mean float64
	Max  float64
}

// CollectResults extracts all station results from a HashMap
func CollectResults(hm *HashMap) []Result {
	var results []Result

	hm.Iterate(func(s *Station) {
		results = append(results, Result{
			Name: string(s.Name),
			Min:  float64(s.Min) / 10.0,
			Mean: float64(s.Sum) / float64(s.Count) / 10.0,
			Max:  float64(s.Max) / 10.0,
		})
	})

	return results
}

// SortResults sorts results alphabetically by station name
func SortResults(results []Result) {
	sort.Slice(results, func(i, j int) bool {
		return results[i].Name < results[j].Name
	})
}

// FormatOutput formats results in the 1BRC output format
// Format: {Station1=min/mean/max, Station2=min/mean/max, ...}
func FormatOutput(results []Result) string {
	SortResults(results)

	var sb strings.Builder
	sb.WriteByte('{')

	for i, r := range results {
		if i > 0 {
			sb.WriteString(", ")
		}
		// Format: Name=min/mean/max
		// Round mean to 1 decimal place
		sb.WriteString(r.Name)
		sb.WriteByte('=')
		sb.WriteString(formatTemp(r.Min))
		sb.WriteByte('/')
		sb.WriteString(formatTemp(r.Mean))
		sb.WriteByte('/')
		sb.WriteString(formatTemp(r.Max))
	}

	sb.WriteByte('}')
	return sb.String()
}

// formatTemp formats a temperature with 1 decimal place
func formatTemp(t float64) string {
	// Round to 1 decimal place using standard rounding
	return fmt.Sprintf("%.1f", t)
}
