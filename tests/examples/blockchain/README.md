# CX chain examples of 2019 and 2020

These are the examples of the old CX chains. A `-bc.cx` file was the
blockchain code that made the state, and a `-txn.cx` file was transaction
code that ran new code against that state. Here TestExecutionRecords runs
them as plain programs.

The chains of today are in [cx-chain](https://github.com/skycoin/cx-chain).
A call there runs a function already in the state, so a `-txn.cx` file has
no chain form. cx-chain runs the `-bc.cx` programs as follows.

| program | genesis | in place of the `-txn.cx` file |
|---|---|---|
| `counter-bc.cx` | runs | the call `bc.incCounter` |
| `hello-world-bc.cx` | runs | the call `bc.helloWorld` |
| `contract-bc.cx` | runs | none, see `contract.cx` of cx-chain |
| `slices-bc.cx` | runs | none, see `slices.cx` of cx-chain |
| `genetic-bc.cx` | refused, it uses `f32` (decision D194) | see `genetic.cx` of cx-chain, which uses integers |

```
cx-chain spec > spec.txt
cx-chain genesis --spec spec.txt -o counter.cxstate counter-bc.cx
cx-chain apply --spec spec.txt --state counter.cxstate --call bc.incCounter
```
