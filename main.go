package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/encoding/charmap"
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
	dateFormat = "02/01/2006"
)

var httpClient = &http.Client{
	Timeout: 15 * time.Second,
}

func fetchRatesForDate(date time.Time, wg *sync.WaitGroup, resultsChan chan<- RateInfo) {
	defer wg.Done()

	dateStr := date.Format(dateFormat)
	url := apiURLBase + dateStr

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Printf("Request error %s: %v", dateStr, err)
		return
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/105.0.0.0 Safari/537.36")

	resp, err := httpClient.Do(req)
	if err != nil {
		log.Printf("Date request error %s: %v", dateStr, err)
		return
	}
	defer resp.Body.Close()

	decoder := xml.NewDecoder(resp.Body)

	decoder.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		switch strings.ToLower(charset) {
		case "windows-1251":
			return charmap.Windows1251.NewDecoder().Reader(input), nil
		default:
			return nil, fmt.Errorf("unsupported charset: %s", charset)
		}
	}

	var valCurs ValCurs
	err = decoder.Decode(&valCurs)

	if err != nil {
		log.Printf("XML parsing error for date %s: %v", dateStr, err)
		return
	}

	if len(valCurs.Valutes) == 0 {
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
	fmt.Println("Get data from CBR")

	var wg sync.WaitGroup
	resultsChan := make(chan RateInfo, daysFetch*35)

	for i := 0; i < daysFetch; i++ {
		date := time.Now().AddDate(0, 0, -i)
		wg.Add(1)
		go fetchRatesForDate(date, &wg, resultsChan)
	}

	//gorutine to close chan
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	maxRate := RateInfo{Value: 0}
	minRate := RateInfo{Value: math.MaxFloat64}
	var totalSum float64
	var rateCount int

	fmt.Println("Analyzing...")

	for rate := range resultsChan {
		if rate.Value > maxRate.Value {
			maxRate = rate
		}
		if rate.Value < minRate.Value {
			minRate = rate
		}
		totalSum += rate.Value
		rateCount++
	}

	if rateCount == 0 {
		log.Fatal("Dont get any curses.")
		return
	}

	averageRate := totalSum / float64(rateCount)

	//Print results
	fmt.Println("\n--- Results for 90 days ---")
	fmt.Printf("Max: %.4f RUB\n", maxRate.Value)
	fmt.Printf("    Valute: %s\n", maxRate.Currency)
	fmt.Printf("    Date: %s\n", maxRate.Date)

	fmt.Printf("\nMin: %.4f RUB\n", minRate.Value)
	fmt.Printf("    Valute: %s\n", minRate.Currency)
	fmt.Printf("    Date: %s\n", minRate.Date)

	fmt.Printf("\nAvg: %.4f RUB\n", averageRate)
	fmt.Println("---------------------------------------------")
}
