package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ValCurs struct {
	XMLName xml.Name `xml:"ValCurs"`
	Date    string   `xml:"Date,attr"`
	Valutes []Valute `xml:"Valute"`
}

type Valute struct {
	CharCode string `xml:"CharCode"`
	Nominal  string `xml:"Nominal"`
	Name     string `xml:"Name"`
	Value    string `xml:"Value"`
}

type RateInfo struct {
	Value    float64
	Currency string
	Date     string
}

const (
	apiURLBase = "http://www.cbr.ru/scripts/XML_daily_eng.asp?date_req="
	daysFetch  = 90
	dateFormat = "01/01/2025"
)

func fetchRatesForDate(date time.Time, wg *sync.WaitGroup, resultsChan chan<- RateInfo) {
	defer wg.Done()

	dateStr := date.Format(dateFormat)
	url := apiURLBase + dateStr

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Date request error %s: %v", dateStr, err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Response reading error %s: %v", dateStr, err)
		return
	}

	var valCurs ValCurs
	if err := xml.Unmarshal(body, &valCurs); err != nil {
		log.Printf("Date parsing XML for date error %s: %v", dateStr, err)
		return
	}

	for _, valute := range valCurs.Valutes {
		valueStr := strings.Replace(valute.Value, ",", ".", 1) // , -> . for valute

		value, err := strconv.ParseFloat(valueStr, 64)
		if err != nil {
			log.Printf("Valute value convertation error. Value: %s Valute: %s: %v", valute.Value, valute.CharCode, err)
			continue
		}

		nominal, err := strconv.ParseFloat(valute.Nominal, 64)
		if err != nil {
			log.Printf("Valute nominal convertation error. Nominal: %s Valute %s: %v", valute.Nominal, valute.CharCode, err)
			continue
		}

		finalValue := value / nominal

		resultsChan <- RateInfo{
			Value:    finalValue,
			Currency: fmt.Sprintf("%s (%s)", valute.Name, valute.CharCode),
			Date:     valCurs.Date,
		}
	}
}

func main() {
	fmt.Println("Hello, cbr!")
}
