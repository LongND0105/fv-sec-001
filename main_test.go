package main

import (
	"os"
	"testing"
)

func TestConvertToResults(t *testing.T) {
	stats := map[string]*CampaignStats{
		"CMP001": {
			CampaignID:       "CMP001",
			TotalImpressions: 26000,
			TotalClicks:      640,
			TotalSpend:       93.70,
			TotalConversions: 27,
		},
		"CMP002": {
			CampaignID:       "CMP002",
			TotalImpressions: 16500,
			TotalClicks:      270,
			TotalSpend:       59.00,
			TotalConversions: 9,
		},
		"CMP003": {
			CampaignID:       "CMP003",
			TotalImpressions: 5000,
			TotalClicks:      60,
			TotalSpend:       15.00,
			TotalConversions: 3,
		},
	}

	results := convertToResults(stats)

	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}

	// Check CMP001
	for _, r := range results {
		if r.CampaignID == "CMP001" {
			expectedCTR := 640.0 / 26000.0
			if r.CTR < expectedCTR-0.0001 || r.CTR > expectedCTR+0.0001 {
				t.Errorf("CMP001 CTR mismatch: got %.6f, expected %.6f", r.CTR, expectedCTR)
			}

			expectedCPA := 93.70 / 27
			if r.CPA < expectedCPA-0.01 || r.CPA > expectedCPA+0.01 {
				t.Errorf("CMP001 CPA mismatch: got %.2f, expected %.2f", r.CPA, expectedCPA)
			}
		}
	}
}

func TestWriteResultsToCSV(t *testing.T) {
	results := []Result{
		{
			CampaignID:       "CMP001",
			TotalImpressions: 1000,
			TotalClicks:      50,
			TotalSpend:       100.0,
			TotalConversions: 10,
			CTR:              0.05,
			CPA:              10.0,
		},
	}

	tmpFile := "test_output.csv"
	defer os.Remove(tmpFile)

	err := writeResultsToCSV(results, tmpFile)
	if err != nil {
		t.Errorf("writeResultsToCSV failed: %v", err)
	}

	// Check file exists
	if _, err := os.Stat(tmpFile); os.IsNotExist(err) {
		t.Error("Output file was not created")
	}
}

func BenchmarkProcessLargeCSV(b *testing.B) {
	input := "./data/ad_data.csv"
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		stats, err := processLargeCSV(input)
		if err != nil {
			b.Fatalf("processLargeCSV error: %v", err)
		}
		if len(stats) == 0 {
			b.Fatal("no stats produced")
		}
	}
}