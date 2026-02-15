package main

import (
	"encoding/json"
	"log"
	"net/http"
	"wallet-fetcher/eth"
	"sync"
)

type FullWallet struct {
	Data       *eth.WalletData `json:"wallet"`
	Tx         []eth.Tx        `json:"transactions"`
	TokenTx    []eth.TokenTx   `json:"tokenTransfers"`
}

func walletHandler(w http.ResponseWriter, r *http.Request) {

	address := r.URL.Query().Get("address")
	if address == "" {
		http.Error(w, "Missing address", 400)
		return
	}

	var wg sync.WaitGroup
	wg.Add(2)

	var data *eth.WalletData
	var tx []eth.Tx
	var tokenTx []eth.TokenTx
	var err1, err2 error

	go func() {
		defer wg.Done()
		data, err1 = eth.FetchWalletData(address)
	}()

	go func() {
		defer wg.Done()
		tx, tokenTx, err2 = eth.FetchTransactions(address)
	}()

	wg.Wait()

	if err1 != nil || err2 != nil {
		http.Error(w, "Fetch error", 500)
		return
	}

	result := FullWallet{
		Data: data,
		Tx: tx,
		TokenTx: tokenTx,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func main() {

	http.HandleFunc("/wallet", walletHandler)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
