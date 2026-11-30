package fiberchain

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"sync"

	"github.com/skycoin/skycoin/src/cipher"
	"github.com/skycoin/skycoin/src/coin"
	"github.com/skycoin/skycoin/src/util/fee"

	chain "github.com/skycoin/skycoin-cx/t5-cx-runtime-chain"
)

// LedgerConfig is what a node needs to check a CX chain on a fiber chain:
// the spec and its text, the hash of the program sources, the genesis run
// of the node itself, the coin hour burn factor and the most bytes of
// transactions in a block. The publisher also has its secret key.
type LedgerConfig struct {
	LedgerConfigSpec         chain.Spec
	LedgerConfigSpecText     []byte
	LedgerConfigProgramHash  [sha256.Size]byte
	LedgerConfigGenesis      chain.Step
	LedgerConfigBurnFactor   uint32
	LedgerConfigBlockSizeMax uint32
	LedgerConfigPublisherKey cipher.SecKey
}

// ledgerReceiptCoins is what the genesis entry gives the receipt chain, a
// million coins in droplets. Its coins earn the coin hours each receipt burns.
const ledgerReceiptCoins uint64 = 1_000_000 * 1_000_000

// ledgerStatesKept is how many of the latest blocks keep their state. Older
// blocks keep their calls and hashes only.
const ledgerStatesKept = 64

// ledgerReceiptKeySeed starts the seed of the key of the receipt chain, which
// is derived from the publisher key so payments never spend its output.
const ledgerReceiptKeySeed = "cx fiber chain receipt key\n"

// Ledger checks the blocks of a fiber chain and keeps the CX state after
// each, see docs/ChainOnSkycoin.md. Its BlockCheck and BlockBodyFinish are the
// hooks of the same names in the visor.Config of a node.
type Ledger struct {
	ledgerConfig         LedgerConfig
	ledgerReceiptKey     cipher.SecKey
	ledgerReceiptAddress cipher.Address
	ledgerMutex          sync.Mutex
	ledgerBlocks         map[cipher.SHA256]*LedgerBlock
	ledgerOrder          []cipher.SHA256
	ledgerCalls          map[cipher.SHA256]cipher.SHA256
}

// LedgerBlock is the CX side of one block: its sequence and header hash,
// the genesis output of the chain, whether the genesis entry is in, the
// state hash before and after the block, the state after it while it is
// kept, the receipt output the next receipt spends, and the calls.
type LedgerBlock struct {
	LedgerBlockSequence      uint64
	LedgerBlockHash          cipher.SHA256
	LedgerBlockGenesisOutput cipher.SHA256
	LedgerBlockStarted       bool
	LedgerBlockPreviousHash  [sha256.Size]byte
	LedgerBlockStateHash     [sha256.Size]byte
	LedgerBlockState         []byte
	LedgerBlockReceiptOutput coin.UxOut
	LedgerBlockCalls         []LedgerCall
}

// LedgerCall is one call of a block: its transaction, its text, what it
// gave and, for a refused call, why.
type LedgerCall struct {
	LedgerCallTransaction cipher.SHA256
	LedgerCallText        string
	LedgerCallResult      CallResult
	LedgerCallMessage     string
}

// LedgerNew returns a ledger with no blocks checked yet.
func LedgerNew(config LedgerConfig) (*Ledger, error) {
	ledger := &Ledger{ledgerConfig: config, ledgerBlocks: map[cipher.SHA256]*LedgerBlock{}, ledgerCalls: map[cipher.SHA256]cipher.SHA256{}}
	if config.LedgerConfigBurnFactor == 0 {
		return nil, errors.New("the coin hour burn factor is 0")
	}
	if config.LedgerConfigPublisherKey != (cipher.SecKey{}) {
		receiptKey, err := ReceiptKey(config.LedgerConfigPublisherKey)
		if err != nil {
			return nil, err
		}
		ledger.ledgerReceiptKey = receiptKey
		ledger.ledgerReceiptAddress = cipher.MustAddressFromSecKey(receiptKey)
	}
	return ledger, nil
}

// BlockFind returns the CX side of the block with header hash, false when
// the ledger has not checked it.
func (ledger *Ledger) BlockFind(hash cipher.SHA256) (LedgerBlock, bool) {
	ledger.ledgerMutex.Lock()
	defer ledger.ledgerMutex.Unlock()
	block, found := ledger.ledgerBlocks[hash]
	if !found {
		return LedgerBlock{}, false
	}
	return *block, true
}

// CallFind returns the block that holds the call of transaction and the
// index of the call in it, false when no checked block holds it.
func (ledger *Ledger) CallFind(transaction cipher.SHA256) (LedgerBlock, int, bool) {
	ledger.ledgerMutex.Lock()
	defer ledger.ledgerMutex.Unlock()
	block, found := ledger.ledgerBlocks[ledger.ledgerCalls[transaction]]
	if !found {
		return LedgerBlock{}, 0, false
	}
	for index, call := range block.LedgerBlockCalls {
		if call.LedgerCallTransaction == transaction {
			return *block, index, true
		}
	}
	return LedgerBlock{}, 0, false
}

// ReceiptKey returns the key of the receipt chain of the publisher with
// publisherKey. Only the publisher can derive it.
func ReceiptKey(publisherKey cipher.SecKey) (cipher.SecKey, error) {
	_, receiptKey, err := cipher.GenerateDeterministicKeyPair(append([]byte(ledgerReceiptKeySeed), publisherKey[:]...))
	return receiptKey, err
}

// BlockCheck runs the calls of b on the state after its parent and refuses
// b when its CX data is wrong, see docs/ChainOnSkycoin.md. A block it has
// checked before passes again.
func (ledger *Ledger) BlockCheck(b coin.SignedBlock) error {
	ledger.ledgerMutex.Lock()
	defer ledger.ledgerMutex.Unlock()
	hash := b.HashHeader()
	if _, found := ledger.ledgerBlocks[hash]; found {
		return nil
	}
	var next *LedgerBlock
	if b.Seq() == 0 {
		if len(b.Body.Transactions) != 1 || len(b.Body.Transactions[0].Out) != 1 {
			return errors.New("CX chain: the genesis block has not one output")
		}
		next = &LedgerBlock{LedgerBlockGenesisOutput: coin.CreateUnspents(b.Head, b.Body.Transactions[0])[0].Hash()}
	} else {
		parent, found := ledger.ledgerBlocks[b.Head.PrevHash]
		if !found {
			return fmt.Errorf("CX chain: block %d follows a block this node has not checked", b.Seq())
		}
		var err error
		if next, err = ledger.ledgerBlockRun(parent, b.Head, b.Body.Transactions, true); err != nil {
			return fmt.Errorf("CX chain: block %d refused: %w", b.Seq(), err)
		}
	}
	next.LedgerBlockHash = hash
	ledger.ledgerBlocks[hash] = next
	ledger.ledgerOrder = append(ledger.ledgerOrder, hash)
	for _, call := range next.LedgerBlockCalls {
		ledger.ledgerCalls[call.LedgerCallTransaction] = hash
	}
	if old := len(ledger.ledgerOrder) - 1 - ledgerStatesKept; old >= 0 {
		ledger.ledgerBlocks[ledger.ledgerOrder[old]].LedgerBlockState = nil
	}
	return nil
}

// BlockBodyFinish returns the transactions of the block the publisher makes
// on head from txns, in their order: with the receipt added when they
// hold calls, and without calls when they hold the genesis entry. It drops
// the last calls when the receipt would not fit in the block.
func (ledger *Ledger) BlockBodyFinish(head *coin.SignedBlock, txns coin.Transactions) (coin.Transactions, error) {
	ledger.ledgerMutex.Lock()
	defer ledger.ledgerMutex.Unlock()
	parent, found := ledger.ledgerBlocks[head.HashHeader()]
	if !found {
		return nil, fmt.Errorf("CX chain: block %d is not checked", head.Seq())
	}
	var kept coin.Transactions
	for index := range txns {
		if kind, _, cx := PayloadRead(&txns[index]); cx && kind == PayloadKindCall && (!parent.LedgerBlockStarted || ledgerGenesisSpent(parent, txns)) {
			continue
		}
		kept = append(kept, txns[index])
	}
	provisional := coin.BlockHeader{BkSeq: head.Seq() + 1, Time: head.Time() + 1, PrevHash: head.HashHeader()}
	for {
		run, err := ledger.ledgerBlockRun(parent, provisional, kept, false)
		if err != nil {
			return nil, fmt.Errorf("CX chain: block %d: %w", provisional.BkSeq, err)
		}
		if len(run.LedgerBlockCalls) == 0 {
			return kept, nil
		}
		receipt, err := ledger.ledgerReceiptMake(parent, head.Time(), run)
		if err != nil {
			return nil, fmt.Errorf("CX chain: block %d: %w", provisional.BkSeq, err)
		}
		block := append(kept[:len(kept):len(kept)], receipt)
		size, err := block.Size()
		if err != nil {
			return nil, err
		}
		if size <= ledger.ledgerConfig.LedgerConfigBlockSizeMax {
			return block, nil
		}
		last := len(kept) - 1
		for ; last >= 0; last-- {
			if kind, _, cx := PayloadRead(&kept[last]); cx && kind == PayloadKindCall {
				break
			}
		}
		kept = append(kept[:last:last], kept[last+1:]...)
	}
}

// ledgerGenesisSpent returns true when txns spend the genesis output of a
// chain whose genesis entry is not in yet.
func ledgerGenesisSpent(parent *LedgerBlock, txns coin.Transactions) bool {
	for index := range txns {
		if !parent.LedgerBlockStarted && ledgerSpends(&txns[index], parent.LedgerBlockGenesisOutput) {
			return true
		}
	}
	return false
}

// GenesisEntryMake returns the genesis entry the publisher sends on a chain
// with genesisBlock and head time headTime, see docs/ChainOnSkycoin.md.
func (ledger *Ledger) GenesisEntryMake(genesisBlock coin.SignedBlock, headTime uint64) (coin.Transaction, error) {
	var txn coin.Transaction
	if ledger.ledgerReceiptKey == (cipher.SecKey{}) {
		return txn, errors.New("only the publisher makes the genesis entry")
	}
	output := coin.CreateUnspents(genesisBlock.Head, genesisBlock.Body.Transactions[0])[0]
	if address := cipher.MustAddressFromSecKey(ledger.ledgerConfig.LedgerConfigPublisherKey); output.Body.Address != address {
		return txn, fmt.Errorf("the genesis output is at %s, not at the publisher address %s", output.Body.Address, address)
	}
	hours, err := output.CoinHours(headTime)
	if err != nil {
		return txn, err
	}
	genesis := ledger.ledgerConfig.LedgerConfigGenesis
	payloadOutputs, err := PayloadOutputsMake(PayloadKindGenesis, GenesisEncode(Genesis{
		GenesisSpecText:     ledger.ledgerConfig.LedgerConfigSpecText,
		GenesisProgramHash:  ledger.ledgerConfig.LedgerConfigProgramHash,
		GenesisCompiledHash: genesis.StepPreviousHash,
		GenesisStateHash:    genesis.StepHash,
		GenesisStepCount:    genesis.StepStepCount,
	}))
	if err != nil {
		return txn, err
	}
	payloadCoins := uint64(len(payloadOutputs)) * PayloadOutputCoins
	if output.Body.Coins <= ledgerReceiptCoins+payloadCoins {
		return txn, fmt.Errorf("the genesis output has %d droplets, the receipt chain takes %d", output.Body.Coins, ledgerReceiptCoins)
	}
	rest := fee.RemainingHours(hours, ledger.ledgerConfig.LedgerConfigBurnFactor)
	outputs := append([]coin.TransactionOutput{
		{Address: ledger.ledgerReceiptAddress, Coins: ledgerReceiptCoins, Hours: rest / 2},
		{Address: output.Body.Address, Coins: output.Body.Coins - ledgerReceiptCoins - payloadCoins, Hours: rest - rest/2},
	}, payloadOutputs...)
	return transactionSign(output.Hash(), outputs, ledger.ledgerConfig.LedgerConfigPublisherKey)
}

// ledgerBlockRun runs the transactions of the block with head that follows
// parent and returns the CX side of the block. With receiptWanted a block
// with calls must hold its receipt, and the receipt must match the calls.
// The receipt may be anywhere, as the publisher sorts a block by fee.
func (ledger *Ledger) ledgerBlockRun(parent *LedgerBlock, head coin.BlockHeader, txns coin.Transactions, receiptWanted bool) (*LedgerBlock, error) {
	if parent.LedgerBlockStarted && parent.LedgerBlockState == nil {
		return nil, fmt.Errorf("the state after block %d is no longer kept", parent.LedgerBlockSequence)
	}
	next := &LedgerBlock{
		LedgerBlockSequence:      head.BkSeq,
		LedgerBlockGenesisOutput: parent.LedgerBlockGenesisOutput,
		LedgerBlockStarted:       parent.LedgerBlockStarted,
		LedgerBlockPreviousHash:  parent.LedgerBlockStateHash,
		LedgerBlockStateHash:     parent.LedgerBlockStateHash,
		LedgerBlockState:         parent.LedgerBlockState,
		LedgerBlockReceiptOutput: parent.LedgerBlockReceiptOutput,
	}
	genesisSeen := false
	var receipt *coin.Transaction
	var receiptPayload []byte
	for index := range txns {
		txn := &txns[index]
		kind, payload, cx := PayloadRead(txn)
		switch {
		case !next.LedgerBlockStarted && ledgerSpends(txn, next.LedgerBlockGenesisOutput):
			if !cx || kind != PayloadKindGenesis {
				return nil, fmt.Errorf("transaction %s spends the genesis output and is not the genesis entry", txn.Hash().Hex())
			}
			if err := ledger.ledgerGenesisCheck(payload); err != nil {
				return nil, err
			}
			genesis := ledger.ledgerConfig.LedgerConfigGenesis
			receiptOutput, err := coin.CreateUnspent(head, *txn, 0)
			if err != nil {
				return nil, err
			}
			next.LedgerBlockStarted = true
			next.LedgerBlockPreviousHash = genesis.StepPreviousHash
			next.LedgerBlockStateHash = genesis.StepHash
			next.LedgerBlockState = genesis.StepState
			next.LedgerBlockReceiptOutput = receiptOutput
			genesisSeen = true
		case next.LedgerBlockStarted && ledgerSpends(txn, next.LedgerBlockReceiptOutput.Hash()):
			if !cx || kind != PayloadKindReceipt {
				return nil, fmt.Errorf("transaction %s spends the receipt output and is not a receipt", txn.Hash().Hex())
			}
			receipt, receiptPayload = txn, payload
		case cx && kind == PayloadKindCall:
			if !next.LedgerBlockStarted {
				return nil, fmt.Errorf("call %s comes before the genesis entry", txn.Hash().Hex())
			}
			if genesisSeen {
				return nil, fmt.Errorf("call %s is in the block of the genesis entry", txn.Hash().Hex())
			}
			ledger.ledgerCallRun(next, txn.Hash(), payload)
		}
	}
	if receipt == nil {
		if receiptWanted && len(next.LedgerBlockCalls) > 0 {
			return nil, errors.New("the block has calls and no receipt")
		}
		return next, nil
	}
	if len(next.LedgerBlockCalls) == 0 {
		return nil, errors.New("the block has a receipt and no calls")
	}
	if err := ledgerReceiptCheck(next, receiptPayload); err != nil {
		return nil, err
	}
	receiptOutput, err := coin.CreateUnspent(head, *receipt, 0)
	if err != nil {
		return nil, err
	}
	next.LedgerBlockReceiptOutput = receiptOutput
	return next, nil
}

// ledgerCallRun runs the call with text payload of transaction on the state
// of next, and records the call. A refused call leaves the state as it was.
func (ledger *Ledger) ledgerCallRun(next *LedgerBlock, transaction cipher.SHA256, payload []byte) {
	record := LedgerCall{LedgerCallTransaction: transaction, LedgerCallText: string(payload)}
	call, problem := chain.CallParse(string(payload))
	var step chain.Step
	if problem == nil {
		step, problem = chain.StepApply(next.LedgerBlockState, ledger.ledgerConfig.LedgerConfigSpec, call)
	}
	record.LedgerCallResult.CallResultStepCount = step.StepStepCount
	if problem != nil {
		record.LedgerCallResult.CallResultRefusalCode = problem.RefusalCode
		record.LedgerCallMessage = problem.RefusalMessage
	} else {
		next.LedgerBlockState = step.StepState
		next.LedgerBlockStateHash = step.StepHash
	}
	next.LedgerBlockCalls = append(next.LedgerBlockCalls, record)
}

// ledgerGenesisCheck returns nil when the genesis entry with payload is the
// one this node makes: the same spec text, program and genesis run.
func (ledger *Ledger) ledgerGenesisCheck(payload []byte) error {
	genesis, err := GenesisDecode(payload)
	if err != nil {
		return err
	}
	config := ledger.ledgerConfig
	switch {
	case !bytes.Equal(genesis.GenesisSpecText, config.LedgerConfigSpecText):
		return fmt.Errorf("the genesis entry has the chain spec %q, this node runs %q", genesis.GenesisSpecText, config.LedgerConfigSpecText)
	case genesis.GenesisProgramHash != config.LedgerConfigProgramHash:
		return fmt.Errorf("the genesis entry has the program %x, this node runs %x", genesis.GenesisProgramHash, config.LedgerConfigProgramHash)
	case genesis.GenesisCompiledHash != config.LedgerConfigGenesis.StepPreviousHash ||
		genesis.GenesisStateHash != config.LedgerConfigGenesis.StepHash ||
		genesis.GenesisStepCount != config.LedgerConfigGenesis.StepStepCount:
		return fmt.Errorf("the genesis entry says %x to %x in %d steps, this node gives %x to %x in %d",
			genesis.GenesisCompiledHash, genesis.GenesisStateHash, genesis.GenesisStepCount,
			config.LedgerConfigGenesis.StepPreviousHash, config.LedgerConfigGenesis.StepHash, config.LedgerConfigGenesis.StepStepCount)
	}
	return nil
}

// ledgerReceiptCheck returns nil when the receipt with payload says what
// the calls of next gave.
func ledgerReceiptCheck(next *LedgerBlock, payload []byte) error {
	receipt, err := ReceiptDecode(payload)
	if err != nil {
		return err
	}
	if receipt.ReceiptPreviousHash != next.LedgerBlockPreviousHash || receipt.ReceiptStateHash != next.LedgerBlockStateHash {
		return fmt.Errorf("the receipt says %x to %x, the calls give %x to %x", receipt.ReceiptPreviousHash, receipt.ReceiptStateHash, next.LedgerBlockPreviousHash, next.LedgerBlockStateHash)
	}
	if len(receipt.ReceiptResults) != len(next.LedgerBlockCalls) {
		return fmt.Errorf("the receipt has %d calls, the block %d", len(receipt.ReceiptResults), len(next.LedgerBlockCalls))
	}
	for index, result := range receipt.ReceiptResults {
		if got := next.LedgerBlockCalls[index].LedgerCallResult; result != got {
			return fmt.Errorf("the receipt says call %d took %d steps with refusal code %d, it takes %d with %d", index, result.CallResultStepCount, result.CallResultRefusalCode, got.CallResultStepCount, got.CallResultRefusalCode)
		}
	}
	return nil
}

// ledgerReceiptMake returns the receipt of run, the block on parent, for
// head time headTime. It spends the receipt output of parent.
func (ledger *Ledger) ledgerReceiptMake(parent *LedgerBlock, headTime uint64, run *LedgerBlock) (coin.Transaction, error) {
	var txn coin.Transaction
	if ledger.ledgerReceiptKey == (cipher.SecKey{}) {
		return txn, errors.New("only the publisher makes receipts")
	}
	receipt := Receipt{ReceiptPreviousHash: run.LedgerBlockPreviousHash, ReceiptStateHash: run.LedgerBlockStateHash}
	for _, call := range run.LedgerBlockCalls {
		receipt.ReceiptResults = append(receipt.ReceiptResults, call.LedgerCallResult)
	}
	payloadOutputs, err := PayloadOutputsMake(PayloadKindReceipt, ReceiptEncode(receipt))
	if err != nil {
		return txn, err
	}
	input := parent.LedgerBlockReceiptOutput
	hours, err := input.CoinHours(headTime)
	if err != nil {
		return txn, err
	}
	if hours == 0 {
		return txn, errors.New("the receipt output has no coin hours to burn")
	}
	payloadCoins := uint64(len(payloadOutputs)) * PayloadOutputCoins
	if input.Body.Coins <= payloadCoins {
		return txn, errors.New("the receipt output has too few coins left")
	}
	outputs := append([]coin.TransactionOutput{{
		Address: ledger.ledgerReceiptAddress,
		Coins:   input.Body.Coins - payloadCoins,
		Hours:   fee.RemainingHours(hours, ledger.ledgerConfig.LedgerConfigBurnFactor),
	}}, payloadOutputs...)
	return transactionSign(input.Hash(), outputs, ledger.ledgerReceiptKey)
}

// ledgerSpends returns true when txn spends output.
func ledgerSpends(txn *coin.Transaction, output cipher.SHA256) bool {
	for _, input := range txn.In {
		if input == output {
			return true
		}
	}
	return false
}
