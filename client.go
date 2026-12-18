package stockclient

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Akamai (fronting api.nasdaq.com) resets the stream for stale Chrome
// fingerprints, so keep this UA current.
const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

// RetrieveStocksDummy used for testing the proper RetrieveStocksFromAPIgo
func RetrieveStocksDummy() ([]Stock, error) {
	stocks := []Stock{{OrderbookID: "DUMMY", Symbol: "TEST"}}
	return stocks, nil
}

func RetrieveStocks() ([]Stock, error) {
	mm, err := RetrieveStocksMainMarkets()
	if err != nil {
		return nil, err
	}
	fn, err := RetrieveStocksFirstNorth()
	if err != nil {
		return nil, err
	}
	return append(mm, fn...), nil
}

func RetrieveStocksMainMarkets() ([]Stock, error) {
	url := "https://api.nasdaq.com/api/nordic/screener/shares?category=MAIN_MARKET&tableonly=true&page=1&size=1000&segment=LARGE_CAP&segment=MID_CAP&segment=SPAC&segment=SMALL_CAP&lang=en"
	return retrieveStocks(url)
}

func RetrieveStocksFirstNorth() ([]Stock, error) {
	url := "https://api.nasdaq.com/api/nordic/screener/shares?category=FIRST_NORTH&tableonly=true&page=1&size=1000&lang=en"
	return retrieveStocks(url)
}

func retrieveStocks(url string) ([]Stock, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	jsonStr, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	data := serialize[RetrievedListings](jsonStr)
	return data.Data.InstrumentListing.Rows, nil
}

// RetrieveStock using symbols - ex. SSE992
func RetrieveStock(symbol string) (*History, error) {
	client := &http.Client{}
	today := time.Now().String()[:10]
	// url := "http://www.nasdaqomxnordic.com/webproxy/DataFeedProxy.aspx?SubSystem=History&Action=GetChartData&inst.an=id%2Cnm%2Cfnm%2Cisin%2Ctp%2Cchp%2Cycp&FromDate=1986-01-01&ToDate=" + today + "&json=true&showAdjusted=true&app=%2Faktier%2Fmicrosite-MicrositeChart-history&timezone=CET&DefaultDecimals=false&Instrument=" + symbol
	url := fmt.Sprintf("https://api.nasdaq.com/api/nordic/instruments/%s/chart?assetClass=SHARES&fromDate=1986-01-01&toDate=%s&lang=en", symbol, today)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	jsonStr, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	data := serialize[History](jsonStr)
	return data, nil
}

func serialize[T any](jsonStr []byte) *T {
	var data T
	if err := json.Unmarshal(jsonStr, &data); err != nil {
		log.Println("serialize:", err)
	}
	return &data
}
