package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type ConversionRatesResponse struct {
	Result          string             `json:"result"`
	Documentation   string             `json:"documentation"`
	TermsOfUse      string             `json:"terms_of_use"`
	TimeLastUpdate  int64              `json:"time_last_update_unix"`
	BaseCode        string             `json:"base_code"`
	ConversionRates map[string]float64 `json:"conversion_rates"`
}

type ConversionRates struct {
	Timestamp     time.Time          `json:"timestamp"`
	ExchangeRates map[string]float64 `json:"exchange_rates"`
}

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if len(os.Args) < 2 {
		fmt.Println("No command received")
		os.Exit(1)
	}

	args := os.Args[1:]
	val, err := ConvertAmount(args[0], args[1], args[2])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%.2f %s\n", val, args[1])
}

func ConvertAmount(from, to, amount string) (float64, error) {

	file, err := os.OpenFile("rates.json", os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return 0, fmt.Errorf("Error opening file: %v", err)
	}
	defer file.Close()

	var convRates map[string]ConversionRates
	err = json.NewDecoder(file).Decode(&convRates)
	if err == io.EOF {
		convRates = make(map[string]ConversionRates)
	} else if err != nil {
		return 0, fmt.Errorf("Error decoding json: %v", err)
	}

	currencyRates, ok := convRates[from]
	if !ok || time.Now().After(currencyRates.Timestamp.Add(12*time.Hour)) {
		convRates, err = UpdateRatesFile(file, from, convRates)
		if err != nil {
			return 0, err
		}
		currencyRates = convRates[from]
	}

	cr, ok := currencyRates.ExchangeRates[to]
	if !ok {
		return 0, fmt.Errorf("Currency %s not found", to)
	}

	convertingAmount, _ := strconv.ParseFloat(amount, 64)

	return convertingAmount * cr, nil
}

func UpdateRatesFile(file *os.File, from string, convRates map[string]ConversionRates) (map[string]ConversionRates, error) {
	res, err := RetrieveRates(from)
	if err != nil {
		return nil, err
	}

	convRates[from] = ConversionRates{
		Timestamp:     time.Now(),
		ExchangeRates: res.ConversionRates,
	}

	file.Truncate(0)
	file.Seek(0, 0)
	err = json.NewEncoder(file).Encode(convRates)
	if err != nil {
		return nil, fmt.Errorf("Error encoding data to json file: %v", err)
	}

	return convRates, nil
}

func RetrieveRates(from string) (ConversionRatesResponse, error) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	apiKey := os.Getenv("EXCHANGEAPI_KEY")
	res, err := client.Get(fmt.Sprintf("https://v6.exchangerate-api.com/v6/%s/latest/%s", apiKey, strings.ToUpper(from)))
	if err != nil {
		return ConversionRatesResponse{}, fmt.Errorf("Error calling API: %v", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {

		return ConversionRatesResponse{}, fmt.Errorf("Error reading response body: %v", err)
	}

	var data ConversionRatesResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return ConversionRatesResponse{}, fmt.Errorf("Error parsing JSON: %v", err)
	}

	return data, nil
}
