TODO.md

# Todo List for CX

This is a list of notes for compiler issues to fix. Items that were fixed
are removed, and the fixes are in [CHANGELOG.md](CHANGELOG.md). The
[open issues](https://github.com/skycoin/skycoin-cx/issues) are the main
list.

## CX Support for single quoted strings

String literals take every escape of Go. Single quoted literals are not
supported, and CX has no rune literals, so `'a'` is `invalid character
U+0027`.

## Exposing GC functions to user

We need to expose the GC functions to user. For triggering GC operations during waits.

We need to be able to cap the GC execution time.

We need to be able to run GC operations in a second thread.

We need to implement memory remapping and movement of objects during run time.

## Read() function on Windows does not work

Read() reads from terminal?

Should be "ReadInput" or "ReadKeyboardInput" or "ReadUserInput" and needs a better name

## Labeled break and continue

`break` and `continue` act on the innermost loop. Labeled forms, as in Go,
would leave or continue an outer loop.

## Maps for CX

CX needs to have maps implemented

## Runtime error when calling string.ParseDecimalI32 with a string not representing a valid i32 number.

To Reproduce:
```
package main

import "sys/string"
func main()() {
	i := string.ParseDecimalI32("a") // gives runtime error
	k := string.ParseDecimalI32("-2147483649") // gives runtime error
}
```

Parsing methods (str.*) should return an error on failure.
Should return error instead of crashing.
If string is literal, then should be converted at compile time and not run time?

## No compilation error when a function is called without parentheses

```
package pkg

import "sys/string"

func FuncInPkg () {
	string.PrintLine("FuncInPkg called with NO parentheses")
}

package main
import "pkg"

func main () {
	pkg.FuncInPkg
}
```

This is now the compile error `invalid expression`. Go says
`pkg.FuncInPkg (value of type func()) is not used`, which names the problem.

## printf with a verb that does not match its argument

`printf("%s\n", -1)` prints an empty line. Go prints `%!s(int=-1)`, and a
format string that is a literal could be checked at compile time.
