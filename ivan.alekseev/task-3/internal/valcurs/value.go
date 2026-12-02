package valcurs

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

type Value float64

func (v *Value) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var strValur string
	if err := d.DecodeElement(&strValur, &start); err != nil {
		return fmt.Errorf("error parsing xml value: %w", err)
	}

	normalized := strings.ReplaceAll(strValur, ",", ".")

	floatValue, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return fmt.Errorf("error while parsing value %q: %w", normalized, err)
	}

	*v = Value(floatValue)

	return nil
}

func (v *Value) MarshalJSON() ([]byte, error) {
	result, err := json.Marshal(float64(*v))
	if err != nil {
		return nil, fmt.Errorf("error parsing to json: %w", err)
	}

	return result, nil
}
