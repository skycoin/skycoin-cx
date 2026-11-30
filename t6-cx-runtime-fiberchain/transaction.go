package fiberchain

import (
	"errors"
	"fmt"

	"github.com/skycoin/skycoin/src/cipher"
	"github.com/skycoin/skycoin/src/coin"
	"github.com/skycoin/skycoin/src/util/fee"
)

// TransactionPay returns a transaction that spends input, worth coins and
// hours at the head time, with key. It pays outputs, burns the least coin
// hours burnFactor allows and gives the rest back to the address of key in
// its first output.
func TransactionPay(input cipher.SHA256, coins, hours uint64, key cipher.SecKey, outputs []coin.TransactionOutput, burnFactor uint32) (coin.Transaction, error) {
	if hours == 0 {
		return coin.Transaction{}, errors.New("the output has no coin hours to burn")
	}
	var paidCoins, paidHours uint64
	for _, output := range outputs {
		paidCoins += output.Coins
		paidHours += output.Hours
	}
	remaining := fee.RemainingHours(hours, burnFactor)
	if coins <= paidCoins || remaining < paidHours {
		return coin.Transaction{}, fmt.Errorf("the output has %d droplets and %d coin hours, the transaction pays %d and %d", coins, remaining, paidCoins, paidHours)
	}
	address, err := cipher.AddressFromSecKey(key)
	if err != nil {
		return coin.Transaction{}, err
	}
	change := coin.TransactionOutput{Address: address, Coins: coins - paidCoins, Hours: remaining - paidHours}
	return transactionSign(input, append([]coin.TransactionOutput{change}, outputs...), key)
}

// TransactionCallMake returns the transaction of the call with text, see
// TransactionPay for the other arguments.
func TransactionCallMake(input cipher.SHA256, coins, hours uint64, key cipher.SecKey, text string, burnFactor uint32) (coin.Transaction, error) {
	payloadOutputs, err := PayloadOutputsMake(PayloadKindCall, []byte(text))
	if err != nil {
		return coin.Transaction{}, err
	}
	return TransactionPay(input, coins, hours, key, payloadOutputs, burnFactor)
}

// TransactionSplitMake returns a transaction that splits input into count
// outputs to the address of key, of whole coins, and the change, see
// TransactionPay for the other arguments.
func TransactionSplitMake(input cipher.SHA256, coins, hours uint64, key cipher.SecKey, count int, burnFactor uint32) (coin.Transaction, error) {
	address, err := cipher.AddressFromSecKey(key)
	if err != nil {
		return coin.Transaction{}, err
	}
	parts := uint64(count) + 1 //nolint:gosec // count is checked below
	each := coins / parts / 1_000_000 * 1_000_000
	if count <= 0 || each == 0 {
		return coin.Transaction{}, fmt.Errorf("%d droplets do not split into %d outputs of whole coins", coins, count)
	}
	eachHours := fee.RemainingHours(hours, burnFactor) / parts
	if eachHours < uint64(count) {
		return coin.Transaction{}, fmt.Errorf("%d coin hours do not split into %d outputs", hours, count)
	}
	outputs := make([]coin.TransactionOutput, count)
	for index := range outputs {
		outputs[index] = coin.TransactionOutput{Address: address, Coins: each, Hours: eachHours - uint64(index)} // Skycoin refuses equal outputs
	}
	return TransactionPay(input, coins, hours, key, outputs, burnFactor)
}

// transactionSign returns the transaction that spends input with key and
// makes outputs.
func transactionSign(input cipher.SHA256, outputs []coin.TransactionOutput, key cipher.SecKey) (coin.Transaction, error) {
	var txn coin.Transaction
	if err := txn.PushInput(input); err != nil {
		return txn, err
	}
	for _, output := range outputs {
		if err := txn.PushOutput(output.Address, output.Coins, output.Hours); err != nil {
			return txn, err
		}
	}
	if err := txn.SignInputs([]cipher.SecKey{key}); err != nil {
		return txn, err
	}
	return txn, txn.UpdateHeader()
}
