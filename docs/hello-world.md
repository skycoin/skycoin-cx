# Hello world

A CX program needs a `main` package and a `main` function. Built-in
packages such as `sys/string` are imported like any other package. A
function names the globals it uses in a `global` statement at the top of
its body.

```cx
package main

import "sys/string"

var i i32

type Point struct {
	x i32
	y i32
}

func main() {
	global i

	string.PrintLine("Hello World!")

	string.PrintLine("print 2+3*3")
	i32.print(2 + 3*3)

	string.PrintLine("call function sayHi()")
	sayHi()

	var p Point
	p.x = 100
	p.y = 200
	string.PrintLine("print struct point")
	i32.print(p.x)
	i32.print(p.y)

	i = 20
	string.PrintLine("print global variable")
	i32.print(i)

	var local i32
	local = 20
	string.PrintLine("print local variable")
	i32.print(local)
}

func sayHi() {
	string.PrintLine("Hi")
}
```

Save it as `hello.cx` and run `cx hello.cx`. See
[LanguageGuide.md](../LanguageGuide.md) for the rest of the language.
