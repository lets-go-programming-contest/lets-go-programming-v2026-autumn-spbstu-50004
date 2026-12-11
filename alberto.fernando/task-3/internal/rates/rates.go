package rates

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

const (
	dirPerm  = 0o755
	filePerm = 0o644
)

var ErrNoCurrencies = errors.New("xml contains no currencies")

type Rate struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

type valCurs struct {
	XMLName xml.Name `xml:"ValCurs"`
	Valutes []valute `xml:"Valute"`
}

type valute struct {
	NumCode  string `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

func Load(xmlPath string) ([]Rate, error) {
	file, err := os.Open(xmlPath)
	if err != nil {
		return nil, fmt.Errorf("open xml file: %w", err)
	}

	defer func() {
		_ = file.Close()
	}()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	var doc valCurs
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode xml: %w", err)
	}

	if len(doc.Valutes) == 0 {
		return nil, ErrNoCurrencies
	}

	result := make([]Rate, 0, len(doc.Valutes))

	for _, val := range doc.Valutes {
		rate, err := toRate(val)
		if err != nil {
			return nil, err
		}

		result = append(result, rate)
	}

	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Value > result[j].Value
	})

	return result, nil
}

func toRate(val valute) (Rate, error) {
	numCode := 0

	if numStr := strings.TrimSpace(val.NumCode); numStr != "" {
		parsed, err := strconv.Atoi(numStr)
		if err != nil {
			return Rate{}, fmt.Errorf("invalid NumCode %q: %w", val.NumCode, err)
		}

		numCode = parsed
	}

	valueStr := strings.ReplaceAll(strings.TrimSpace(val.Value), ",", ".")

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return Rate{}, fmt.Errorf("invalid Value %q: %w", val.Value, err)
	}

	return Rate{
		NumCode:  numCode,
		CharCode: strings.TrimSpace(val.CharCode),
		Value:    value,
	}, nil
}

func Save(outputPath string, data []Rate) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), dirPerm); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	payload, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("encode json: %w", err)
	}

	if err := os.WriteFile(outputPath, payload, filePerm); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}

	return nil
}
