package jsonwriter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"task-3/internal/currency"
	"task-3/internal/xmlreader"
)

const folderMode = 0o755

func SaveRatesJSON(rates xmlreader.ExchangeRates, targetPath string) {
	parentDir := filepath.Dir(targetPath)

	if mkdirErr := os.MkdirAll(parentDir, folderMode); mkdirErr != nil {
		panic(fmt.Errorf("failure in making directory: %w", mkdirErr))
	}

	outFile, createErr := os.Create(targetPath)
	if createErr != nil {
		panic(fmt.Errorf("failed to create output file: %w", createErr))
	}

	defer func() {
		if closeErr := outFile.Close(); closeErr != nil {
			panic(fmt.Errorf("failed to close file: %w", closeErr))
		}
	}()

	currency.SortByValueDesc(rates.Items)

	jsonEnc := json.NewEncoder(outFile)
	jsonEnc.SetIndent("", "  ")

	if encodeErr := jsonEnc.Encode(rates.Items); encodeErr != nil {
		panic(encodeErr.Error() + " failed encode")
	}
}
