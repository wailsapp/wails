package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/wailsapp/wails/v3/internal/csvtool"
)

// runExportCSV prints a CSV file of an object's records, those of the database at path
// or else its samples, for wails3 edit data export-csv: see csvtool.
func runExportCSV(folder, object, path string, out io.Writer) error {
	exported, err := csvtool.ExportCSV(folder, object, path)
	if err != nil {
		return err
	}
	return printResult(out, exported)
}

// runImportCSV imports the CSV file at file into an object's records, those of the
// database at path or else its samples, for wails3 edit data import-csv, and prints
// what it did: see csvtool. - reads the file from standard input.
func runImportCSV(folder, object, file, path string, in io.Reader, out io.Writer) error {
	var content []byte
	var err error
	if file == "-" || file == "" {
		content, err = io.ReadAll(in)
	} else {
		content, err = os.ReadFile(file)
	}
	if err != nil {
		return err
	}
	imported, err := csvtool.ImportCSV(folder, object, content, path)
	if err != nil {
		return err
	}
	return printResult(out, imported)
}

func printResult(out io.Writer, result any) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(result); err != nil {
		return fmt.Errorf("write the result: %w", err)
	}
	return nil
}
