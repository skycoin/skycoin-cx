# CX chain examples of 2019 and 2020

These are the examples of the old CX chains. A `-bc.cx` file was the
blockchain code that made the state, and a `-txn.cx` file was transaction
code that ran new code against that state. Here TestExecutionRecords runs
them as plain programs.

The chains of today are in [cx-chain](https://github.com/skycoin/cx-chain).
A call there runs a function already in the state, so each `-txn.cx` file
became a `-bc.calls` file of calls. What `slices-txn.cx` did is now the
function `bc.appendAndPrint` of `slices-bc.cx`, and `genetic-bc.cx` picks
30% of the population with integers, as a chain refuses `f32` (decision
D194). The `-txn.cx` files stay as the plain programs they were.

| program | calls | in place of |
|---|---|---|
| `counter-bc.cx` | `counter-bc.calls`, `bc.incCounter` twice | `counter-txn.cx` |
| `hello-world-bc.cx` | `hello-world-bc.calls`, `bc.helloWorld` | `hello-world-txn.cx` |
| `slices-bc.cx` | `slices-bc.calls`, `bc.appendAndPrint` | `slices-txn.cx` |
| `genetic-bc.cx` | `genetic-bc.calls`, `bc.reproduce 10` | `genetic-txn.cx` |
| `contract-bc.cx` | `contract-bc.calls`, `bc.addAddress`, which is empty | none |

A publisher signs a log of the calls, and a second node checks it by
replaying it from the program:

```
cx-chain spec > spec.txt
cx-chain key > key.txt
awk '/^secret_key/ { print $2 }' key.txt > secret.hex
cx-chain publish --spec spec.txt --calls counter-bc.calls --secret-key secret.hex -o counter.cxlog counter-bc.cx
cx-chain replay --spec spec.txt --log counter.cxlog --public-key <public_key of key.txt> counter-bc.cx
```

`make test-examples` of cx-chain publishes and replays every one of them.
