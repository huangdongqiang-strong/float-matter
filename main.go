package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type fixedFloat float64

func (f fixedFloat) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("%.2f", float64(f))), nil
}

func transformJSON(value any, formatIntegers bool) any {
	switch typed := value.(type) {
	case map[string]any:
		for key, nested := range typed {
			typed[key] = transformJSON(nested, formatIntegers)
		}
		return typed
	case []any:
		for index, nested := range typed {
			typed[index] = transformJSON(nested, formatIntegers)
		}
		return typed
	case json.Number:
		if integerValue, err := typed.Int64(); err == nil {
			if formatIntegers {
				return fixedFloat(float64(integerValue))
			}
			return integerValue
		}

		floatValue, err := typed.Float64()
		if err != nil {
			return typed.String()
		}

		if formatIntegers || math.Mod(floatValue, 1) != 0 {
			return fixedFloat(floatValue)
		}

		return floatValue
	default:
		return typed
	}
}

func readInput(path string) ([]byte, error) {
	if path == "" {
		return io.ReadAll(os.Stdin)
	}

	return os.ReadFile(path)
}

func writeOutput(path string, content []byte) error {
	if path == "" {
		_, err := os.Stdout.Write(content)
		return err
	}

	return os.WriteFile(path, content, 0644)
}

func defaultOutputPath(inputPath string) string {
	if inputPath == "" {
		return ""
	}

	extension := filepath.Ext(inputPath)
	base := strings.TrimSuffix(inputPath, extension)
	if extension == "" {
		return inputPath + "_formatted.json"
	}

	return base + "_formatted" + extension
}

func main() {
	inputPath := flag.String("i", "", "input JSON file path; defaults to stdin")
	outputPath := flag.String("o", "", "output JSON file path; defaults to stdout or <input>_formatted.json")
	formatIntegers := flag.Bool("all", false, "format integers as 2-decimal numbers too")
	compact := flag.Bool("compact", false, "emit compact JSON without indentation")
	flag.Parse()

	raw, err := readInput(*inputPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read error:", err)
		os.Exit(1)
	}

	var payload any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&payload); err != nil {
		fmt.Fprintln(os.Stderr, "parse error:", err)
		os.Exit(1)
	}

	transformed := transformJSON(payload, *formatIntegers)

	var output []byte
	if *compact {
		output, err = json.Marshal(transformed)
	} else {
		output, err = json.MarshalIndent(transformed, "", "  ")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal error:", err)
		os.Exit(1)
	}

	resolvedOutputPath := *outputPath
	if resolvedOutputPath == "" && *inputPath != "" {
		resolvedOutputPath = defaultOutputPath(*inputPath)
	}

	if err := writeOutput(resolvedOutputPath, output); err != nil {
		fmt.Fprintln(os.Stderr, "write error:", err)
		os.Exit(1)
	}

	if resolvedOutputPath != "" {
		fmt.Fprintf(os.Stdout, "formatted JSON written to %s\n", resolvedOutputPath)
	}
}