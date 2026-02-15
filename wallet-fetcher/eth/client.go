package eth

import (
	"context"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type WalletData struct {
	Address string `json:"address"`
	Balance string `json:"balance_eth"`
	Block   uint64 `json:"latest_block"`
}

func FetchWalletData(address string) (*WalletData, error) {

	alchemy := os.Getenv("ALCHEMY_URL")

	client, err := ethclient.Dial(alchemy)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()

	// Convert address
	account := common.HexToAddress(address)

	// Get balance in Wei
	balanceWei, err := client.BalanceAt(ctx, account, nil)
	if err != nil {
		return nil, err
	}

	// Convert Wei → ETH
	fBalance := new(big.Float)
	fBalance.SetString(balanceWei.String())

	ethValue := new(big.Float).Quo(
		fBalance,
		big.NewFloat(1e18),
	)

	// Get latest block
	block, err := client.BlockNumber(ctx)
	if err != nil {
		return nil, err
	}

	return &WalletData{
		Address: address,
		Balance: ethValue.Text('f', 6),
		Block:   block,
	}, nil
}