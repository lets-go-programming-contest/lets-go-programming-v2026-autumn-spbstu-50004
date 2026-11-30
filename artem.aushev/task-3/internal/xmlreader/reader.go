package xmlreader

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"

	"task-3/internal/currency"
)

type ExchangeRates struct {
	Name  string              `xml:"name,attr"`
	Date  string              `xml:"Date,attr"`
	Items []currency.RateItem `xml:"Valute"`
}

func ReadRatesXML(filePath string) ExchangeRates {
	xmlFile, openErr := os.Open(filePath)
	if openErr != nil {
		panic(fmt.Sprintln("xml file is uncorrect " + openErr.Error()))
	}

	defer func() {
		if closeErr := xmlFile.Close(); closeErr != nil {
			panic(closeErr)
		}
	}()

	xmlDec := xml.NewDecoder(xmlFile)
	xmlDec.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) {
		return transform.NewReader(r, charmap.Windows1251.NewDecoder()), nil
	}

	var rates ExchangeRates

	if decodeErr := xmlDec.Decode(&rates); decodeErr != nil {
		panic(fmt.Sprintln("The structure of xml file is wrong" + decodeErr.Error()))
	}

	return rates
}
