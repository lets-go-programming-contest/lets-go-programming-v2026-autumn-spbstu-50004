package currency

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

type RateItem struct {
	NumCode  int     `json:"num_code"  xml:"NumCode"`
	CharCode string  `json:"char_code" xml:"CharCode"`
	Value    float64 `json:"value"     xml:"-"`
}

func (item *RateItem) UnmarshalXML(dec *xml.Decoder, elem xml.StartElement) error {
	var raw struct {
		NumCode  int    `xml:"NumCode"`
		CharCode string `xml:"CharCode"`
		RawRate  string `xml:"Value"`
	}

	if decodeErr := dec.DecodeElement(&raw, &elem); decodeErr != nil {
		return fmt.Errorf("failed to decode Valute element: %w", decodeErr)
	}

	normalized := strings.Replace(raw.RawRate, ",", ".", 1)

	parsedRate, parseErr := strconv.ParseFloat(normalized, 64)
	if parseErr != nil {
		return fmt.Errorf("failed to parse Valute value %q: %w", raw.RawRate, parseErr)
	}

	item.NumCode = raw.NumCode
	item.CharCode = raw.CharCode
	item.Value = parsedRate

	return nil
}
