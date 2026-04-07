package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"
)

// CampaignStats aggregates metrics for a single campaign
type CampaignStats struct {
	CampaignID       string
	TotalImpressions int64
	TotalClicks      int64
	TotalSpend       float64
	TotalConversions int64
}

// Result represents aggregated campaign data with computed metrics
type Result struct {
	CampaignID       string
	TotalImpressions int64
	TotalClicks      int64
	TotalSpend       float64
	TotalConversions int64
	CTR              float64
	CPA              float64
}

type CSVRow struct {
	campaignID  string
	impressions int64
	clicks      int64
	spend       float64
	conversions int64
}

// ChunkJob represents a chunk of lines to process
type ChunkJob struct {
	lines []CSVRow
}

// ProcessorResult contains aggregated stats from a worker
type ProcessorResult struct {
	stats map[string]*CampaignStats
	err   error
}

const (
	chunkSize     = 60000
	readerBufSize = 32 * 1024 * 1024
)

func main() {
	inputFile := flag.String("input", "./data/ad_data.csv", "Input CSV file path")
	outputDir := flag.String("output", "./results", "Output directory for results")
	cpuProfile := flag.String("cpuprofile", "", "Write CPU profile to file")
	memProfile := flag.String("memprofile", "", "Write heap profile to file")
	flag.Parse()

	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err != nil {
			log.Fatalf("cannot create cpuprofile: %v", err)
		}
		defer f.Close()
		if err := startCPUProfile(f); err != nil {
			log.Fatalf("cannot start cpu profile: %v", err)
		}
		defer stopCPUProfile()
	}

	startTime := time.Now()

	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		log.Fatalf("failed to create output directory: %v", err)
	}

	stats, err := processLargeCSV(*inputFile)
	if err != nil {
		log.Fatalf("error processing CSV: %v", err)
	}
	if len(stats) == 0 {
		log.Fatal("no data processed from CSV file")
	}

	results := convertToResults(stats)

	if err := generateTopCTR(results, filepath.Join(*outputDir, "top10_ctr.csv")); err != nil {
		log.Fatalf("error generating top10_ctr.csv: %v", err)
	}
	if err := generateTopCPA(results, filepath.Join(*outputDir, "top10_cpa.csv")); err != nil {
		log.Fatalf("error generating top10_cpa.csv: %v", err)
	}

	if *memProfile != "" {
		if err := writeMemProfile(*memProfile); err != nil {
			log.Fatalf("cannot write mem profile: %v", err)
		}
	}

	elapsed := time.Since(startTime)
	fmt.Printf("\nProcessing complete in %.2f seconds\n", elapsed.Seconds())
	fmt.Printf("Total campaigns: %d\n", len(stats))
	fmt.Printf("Results saved to: %s\n", *outputDir)
}

// processLargeCSV reads the CSV file in chunks and processes with goroutines.
func processLargeCSV(filename string) (map[string]*CampaignStats, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	reader := bufio.NewReaderSize(file, readerBufSize)

	// Skip header.
	if _, err := reader.ReadSlice('\n'); err != nil && err != io.EOF {
		return nil, fmt.Errorf("cannot read header: %w", err)
	}

	cpuWorkers := runtime.GOMAXPROCS(0)
	workers := cpuWorkers * 4
	if workers < 4 {
		workers = 4
	}

	jobChan := make(chan ChunkJob, workers*2)
	resultChan := make(chan ProcessorResult, workers)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go processWorker(&wg, jobChan, resultChan)
	}

	go func() {
		chunk := ChunkJob{lines: make([]CSVRow, 0, chunkSize)}

		for {
			line, e := reader.ReadSlice('\n')
			if e != nil && e != io.EOF {
				if len(chunk.lines) > 0 {
					jobChan <- chunk
				}
				close(jobChan)
				return
			}

			line = trimLineEnding(line)
			if len(line) > 0 {
				if row, ok := parseLineFastBytes(line); ok {
					chunk.lines = append(chunk.lines, row)
					if len(chunk.lines) >= chunkSize {
						jobChan <- chunk
						chunk = ChunkJob{lines: make([]CSVRow, 0, chunkSize)}
					}
				}
			}

			if e == io.EOF {
				if len(chunk.lines) > 0 {
					jobChan <- chunk
				}
				close(jobChan)
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	allStats := make(map[string]*CampaignStats, 4096)
	for result := range resultChan {
		if result.err != nil {
			return nil, result.err
		}
		for campaignID, stats := range result.stats {
			if existing, ok := allStats[campaignID]; ok {
				existing.TotalImpressions += stats.TotalImpressions
				existing.TotalClicks += stats.TotalClicks
				existing.TotalSpend += stats.TotalSpend
				existing.TotalConversions += stats.TotalConversions
			} else {
				allStats[campaignID] = stats
			}
		}
	}

	return allStats, nil
}

// parseLineFastBytes parses a CSV line with fixed schema:
// campaign_id,date,impressions,clicks,spend,conversions
// Assumption: no quoted commas/newlines in fields.
func parseLineFastBytes(line []byte) (CSVRow, bool) {
	var idx [5]int
	k := 0
	for i, c := range line {
		if c == ',' {
			if k < 5 {
				idx[k] = i
			}
			k++
			if k == 5 {
				break
			}
		}
	}
	if k < 5 {
		return CSVRow{}, false
	}

	campaignID := string(line[:idx[0]])
	imprB := line[idx[1]+1 : idx[2]]
	clickB := line[idx[2]+1 : idx[3]]
	spendB := line[idx[3]+1 : idx[4]]
	convB := line[idx[4]+1:]

	impr, ok := parseInt64Bytes(imprB)
	if !ok {
		return CSVRow{}, false
	}
	clicks, ok := parseInt64Bytes(clickB)
	if !ok {
		return CSVRow{}, false
	}
	spend, ok := parseFloat2Bytes(spendB)
	if !ok {
		return CSVRow{}, false
	}
	conversions, ok := parseInt64Bytes(convB)
	if !ok {
		return CSVRow{}, false
	}

	return CSVRow{
		campaignID:  campaignID,
		impressions: impr,
		clicks:      clicks,
		spend:       spend,
		conversions: conversions,
	}, true
}

func trimLineEnding(b []byte) []byte {
	n := len(b)
	for n > 0 {
		c := b[n-1]
		if c == '\n' || c == '\r' {
			n--
			continue
		}
		break
	}
	return b[:n]
}

func parseInt64Bytes(b []byte) (int64, bool) {
	if len(b) == 0 {
		return 0, false
	}
	var n int64
	for _, c := range b {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	return n, true
}

func parseFloat2Bytes(b []byte) (float64, bool) {
	// Fast path for positive decimals like "12", "12.3", "12.34"
	if len(b) == 0 {
		return 0, false
	}
	var ip int64
	i := 0
	for i < len(b) && b[i] >= '0' && b[i] <= '9' {
		ip = ip*10 + int64(b[i]-'0')
		i++
	}
	if i == len(b) {
		return float64(ip), true
	}
	if b[i] != '.' {
		return 0, false
	}
	i++

	var fp int64
	scale := 1.0
	for i < len(b) {
		c := b[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		fp = fp*10 + int64(c-'0')
		scale *= 10.0
		i++
	}
	return float64(ip) + float64(fp)/scale, true
}

// processWorker processes chunks of CSV data
func processWorker(wg *sync.WaitGroup, jobChan <-chan ChunkJob, resultChan chan<- ProcessorResult) {
	defer wg.Done()

	for job := range jobChan {
		stats := make(map[string]*CampaignStats, 2048)

		for _, row := range job.lines {
			if stat, ok := stats[row.campaignID]; ok {
				stat.TotalImpressions += row.impressions
				stat.TotalClicks += row.clicks
				stat.TotalSpend += row.spend
				stat.TotalConversions += row.conversions
			} else {
				stats[row.campaignID] = &CampaignStats{
					CampaignID:       row.campaignID,
					TotalImpressions: row.impressions,
					TotalClicks:      row.clicks,
					TotalSpend:       row.spend,
					TotalConversions: row.conversions,
				}
			}
		}

		resultChan <- ProcessorResult{stats: stats}
	}
}

// convertToResults converts CampaignStats to Result with computed metrics
func convertToResults(stats map[string]*CampaignStats) []Result {
	results := make([]Result, 0, len(stats))

	for _, stat := range stats {
		ctr := 0.0
		if stat.TotalImpressions > 0 {
			ctr = float64(stat.TotalClicks) / float64(stat.TotalImpressions)
		}

		cpa := math.MaxFloat64
		if stat.TotalConversions > 0 {
			cpa = stat.TotalSpend / float64(stat.TotalConversions)
		}

		results = append(results, Result{
			CampaignID:       stat.CampaignID,
			TotalImpressions: stat.TotalImpressions,
			TotalClicks:      stat.TotalClicks,
			TotalSpend:       stat.TotalSpend,
			TotalConversions: stat.TotalConversions,
			CTR:              ctr,
			CPA:              cpa,
		})
	}

	return results
}

func generateTopCTR(results []Result, outputFile string) error {
	sort.Slice(results, func(i, j int) bool {
		return results[i].CTR > results[j].CTR
	})
	top10 := results
	if len(results) > 10 {
		top10 = results[:10]
	}
	return writeResultsToCSV(top10, outputFile)
}

func generateTopCPA(results []Result, outputFile string) error {
	filtered := make([]Result, 0, len(results))
	for _, r := range results {
		if r.TotalConversions > 0 {
			filtered = append(filtered, r)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CPA < filtered[j].CPA
	})
	top10 := filtered
	if len(filtered) > 10 {
		top10 = filtered[:10]
	}
	return writeResultsToCSV(top10, outputFile)
}

func writeResultsToCSV(results []Result, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("cannot create file %s: %w", filename, err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{"campaign_id", "total_impressions", "total_clicks", "total_spend", "total_conversions", "CTR", "CPA"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("cannot write header: %w", err)
	}

	for _, r := range results {
		row := []string{
			r.CampaignID,
			fmt.Sprintf("%d", r.TotalImpressions),
			fmt.Sprintf("%d", r.TotalClicks),
			fmt.Sprintf("%.2f", r.TotalSpend),
			fmt.Sprintf("%d", r.TotalConversions),
			fmt.Sprintf("%.4f", r.CTR),
		}
		if r.TotalConversions > 0 {
			row = append(row, fmt.Sprintf("%.2f", r.CPA))
		} else {
			row = append(row, "")
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("cannot write row: %w", err)
		}
	}
	fmt.Printf("Generated: %s\n", filename)
	return nil
}