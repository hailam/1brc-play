package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
)

func main() {
	// Parse command line arguments
	generateRows := flag.Int("generate", 0, "Generate test data with N rows")
	outputFile := flag.String("o", "", "Output file for generated data (default: stdout)")
	cpuProfile := flag.String("cpuprofile", "", "Write CPU profile to file")
	flag.Parse()

	// Start CPU profiling if requested
	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating profile: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}

	// Generate test data if requested
	if *generateRows > 0 {
		if *outputFile != "" {
			err := GenerateFastToFile(*generateRows, *outputFile)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error generating data: %v\n", err)
				os.Exit(1)
			}
		} else {
			err := GenerateFast(*generateRows, os.Stdout)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error generating data: %v\n", err)
				os.Exit(1)
			}
		}
		return
	}

	// Get input file from args
	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s [-generate N] <measurements.txt>\n", os.Args[0])
		os.Exit(1)
	}

	filename := args[0]

	// Set GOMAXPROCS to use all CPUs
	runtime.GOMAXPROCS(runtime.NumCPU())

	// Memory-map the file
	mf, err := MapFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error mapping file: %v\n", err)
		os.Exit(1)
	}
	defer mf.Close()

	// Process in parallel
	hm := ProcessParallel(mf.Data)

	// Collect and format results
	results := CollectResults(hm)
	output := FormatOutput(results)

	fmt.Println(output)
}
