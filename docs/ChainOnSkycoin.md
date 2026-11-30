# CX chains on a Skycoin fiber chain

A CX chain can ride a Skycoin fiber chain. The fiber chain orders the calls,
signs them and charges for them. CX runs each call and every node checks the
result by running it again. `cx chain node` runs such a node and `cx chain
call` sends a call. The state, chain mode and steps are those of
[Chain.md](Chain.md).

One fiber chain holds one CX program. A node is a Skycoin node built from the
skycoin packages, with two hooks of `visor.Config` set, see Skycoin below.

## Data in outputs

A call is a normal Skycoin transaction. It spends an output of the caller and
pays the change back, and its CX data is in extra outputs at the end. Each data
output sends 0.001 coin, the smallest amount at 3 decimals, and no coin hours to
an address that holds 20 bytes of data: an index from 0 and 19 bytes of the
data. The data starts with `cxfc`, a kind and a 2 byte length, so at most 256
outputs and about 4.8 KB fit. The outputs are covered by the signatures like
any other output.

The other option was a new transaction type with a payload. The PQ witness is
the precedent, but it is not signed or hashed (`enc:"-"`), and a call must be
signed. A signed payload changes the transaction encoding and hash, the wire
format and the stored transactions, which touches Skycoin itself. Data outputs
need no change, at the cost of 0.001 coin per 19 bytes left unspendable in the
unspent set. A new transaction type can replace them later without changing
the rest of this design.

| kind | written by | holds |
|---|---|---|
| 1 genesis | publisher | the chain spec text, the program hash, the hash of the compiled program, the genesis state hash and steps |
| 2 call | anyone | the call text of `chain.CallText`, such as `bc.add 5 "in"` |
| 3 receipt | publisher | the state hash before and after the block, and the steps and refusal code of each call |

## Genesis entry

The genesis block of the fiber chain gives all coins to the publisher address.
The first CX transaction is the genesis entry, which spends that genesis output.
The publisher makes it when it starts on an empty chain. Its first output starts
the receipt chain, see below, and its second output is the rest of the coins,
back to the publisher address, from which callers are paid.

The genesis entry holds the whole spec text, so `step_limit` and the memory
sizes are signed into the chain. This closes the gap of the signed log, whose
entries did not commit to the spec. A node refuses the block that holds the
genesis entry unless the spec text is byte for byte its own, the program hash
is the hash of its source files, and its own genesis run reaches the same
compiled program hash, state hash and steps.

The program hash is the sha256 of the sha256 of the base name and of the
content of each source file in order. The compiled program stores the file
names, so a node compiles each file under its base name, and nodes given
other paths to the same files compile the same program.
The chain holds the hash, and the operator gives each node the source files,
as with the spec. Sources of several KB would fill many data outputs, and a
program can be served beside the chain later without changing the hash.

## Receipts

Every block with calls holds one receipt from the publisher. It holds the
state hash the block starts from, the state hash after its last call, and for
each call in order its steps and its refusal code, 0 for a call that ran.

A receipt spends the output of the previous receipt, or the first output of
the genesis entry, and makes the next one. A node knows the receipt of a block
by that input alone, so nobody else can write one. This receipt chain sits at an
address whose key is derived from the publisher key, so the payments of the
publisher address never spend it. Each receipt burns coin hours of the receipt
output, which earns them back from its coins between blocks.

## Order

Calls run in block order, then in transaction order within the block. The
publisher orders a block as Skycoin does, by fee. The hook adds the receipt,
and the sort of the publisher may move it, so the receipt can be anywhere in
the block and covers all its calls. The sort is a total order, so it never
changes the order of the calls among themselves. A block that holds the
genesis entry holds no calls.

## Checking a block

Each node, the publisher included, checks every block before Skycoin executes
it (`BlockCheck`). It starts from the state after the parent block and goes
through the transactions:

- the genesis entry is checked as above and gives the first state;
- a call runs on the current state with `chain.StepApply`;
- the receipt is kept aside, and after the last call it must match what
  the node got.

The node refuses the block, and Skycoin does not execute it, when the receipt
is missing or different, when a call comes before the genesis
entry, or when the genesis output or a receipt output is spent by anything else.
A peer whose publisher signs a wrong state stops at the block before it.

A node keeps the states of the recent blocks by block hash. When it starts on a
database that already holds blocks it checks all of them again from genesis, so
a restarted node reaches the hash of the chain by running every call itself.

## A refused call

A call that names no function, gives bad arguments, faults at run time, fails an
assert or reaches `step_limit` is still a valid Skycoin transaction. It stays in
the block and burns its coin hours. The state does not change, and the receipt
records the refusal code of Chain.md, such as 2004 for a fault and 2007 for the
step limit. Every call pays, so a call that runs to the limit costs its sender as
much as one that does not (D180). Steps are not priced yet.

## Fees

A call pays the normal coin hour burn of its transaction, as every Skycoin
transaction does (D180). `cx chain call` burns the least the node accepts.

## Skycoin

The node needs two hooks in `visor.Config`, nil on Skycoin:

- `BlockBodyFinish` gets the transactions of a block the publisher makes and
  returns the ones the block holds. The CX node adds the receipt here, and
  holds back the calls of a block with the genesis entry.
- `BlockCheck` sees each block before it is executed, on the publisher and on
  every peer, and a block it refuses is not executed.

Nothing else in Skycoin changes, and the transaction format, the wire protocol
and the database are as they were. Without the hooks no code outside the visor
can add a record to a block or refuse one: the daemon executes the blocks it
receives through `Visor.ExecuteSignedBlock` directly.

## Commands

```
cx chain spec > spec.txt
cx chain key > key.txt
awk '/^secret_key/ { print $2 }' key.txt > secret.hex
cx chain fiber --secret-key secret.hex -o fiber.txt
cx chain node --spec spec.txt --fiber fiber.txt --data-dir a --port 46100 --http 46101 --secret-key secret.hex counter.cx
cx chain node --spec spec.txt --fiber fiber.txt --data-dir b --port 46200 --http 46201 --peer 127.0.0.1:46100 counter.cx
cx chain call --node http://127.0.0.1:46101 --secret-key secret.hex --wait --call bc.addCounter 5
cx chain state --node http://127.0.0.1:46201
```

`fiber` writes the fiber chain parameters: the publisher public key, the genesis
address, time, coins and signature. `node` with `--secret-key` publishes the
blocks, and without it checks them. `--http` serves the CX state and the
calls of each block in the CX text form on 127.0.0.1, and takes calls for
`cx chain call`. `call --wait` waits for the block that holds the call and
prints its steps, refusal code and the state hash after the block. `split`
makes several outputs of one, so one key can send several calls into one block.

## Not done yet

- Transport. The nodes talk the Skycoin wire protocol over TCP. Skywire comes
  later.
- Explorer and wallet. The node does not serve the Skycoin REST API.
- Several publishers. One key signs every block. A multi signer fiber chain
  would order the calls, and every signer already checks every block.
- Program distribution. The node is given the source files.
- A transaction type with a signed payload in place of the data outputs.
- Per step pricing.
