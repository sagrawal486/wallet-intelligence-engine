package eth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
)

type Tx struct {
	Hash  string `json:"hash"`
	From  string `json:"from"`
	To    string `json:"to"`
	Value string `json:"value"`
	Time  string `json:"timeStamp"`
}

type TokenTx struct {
	Hash   string `json:"hash"`
	Token  string `json:"tokenSymbol"`
	From   string `json:"from"`
	To     string `json:"to"`
	Value  string `json:"value"`
}

func fetch(url string, target interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return json.NewDecoder(resp.Body).Decode(target)
}

func FetchTransactions(address string) ([]Tx, []TokenTx, error) {

	key := os.Getenv("ETHERSCAN_KEY")

	var normal struct {
		Result []Tx `json:"result"`
	}

	var tokens struct {
		Result []TokenTx `json:"result"`
	}

	normalURL := fmt.Sprintf(
		"https://api.etherscan.io/v2/api?module=account&chainid=1&action=txlist&address=%s&sort=desc&apikey=%s",
		address, key,
	)

	tokenURL := fmt.Sprintf(
		"https://api.etherscan.io/v2/api?module=account&chainid=1&action=tokentx&address=%s&sort=desc&apikey=%s",
		address, key,
	)

	var wg sync.WaitGroup
	wg.Add(2)

	var err1, err2 error

	go func() {
		defer wg.Done()
		err1 = fetch(normalURL, &normal)
	}()

	go func() {
		defer wg.Done()
		err2 = fetch(tokenURL, &tokens)
	}()

	wg.Wait()

	if err1 != nil {
		return nil, nil, err1
	}
	if err2 != nil {
		return nil, nil, err2
	}

	return normal.Result, tokens.Result, nil
}
