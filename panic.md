```go
package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello, playground")

	f1()
}

func f1() {
	fmt.Println("f1 runs ok")
	f2()
}

func f2() {
	fmt.Println("f2 runs ok")

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered in f3", r)
		}
	}()

	f3()
}

func f3() {
	fmt.Println("f3 call panic")

	panic("error from f3")

	// fmt.Println("OMG!! I can't print")
}

//main ---> f1 ---> f2 ---> f3
```

Khi bị panic thì con trỏ chương trình qua về f3 ---> f2 ---> f1 ---> main

```bash
f1 runs ok
f2 runs ok
f3 call panic
panic: error from f3

goroutine 1 [running]:
main.f3()
	/tmp/sandbox1459805038/src/prog.go:27 +0x58
main.f2()
	/tmp/sandbox1459805038/src/prog.go:21 +0x4a
main.f1()
	/tmp/sandbox1459805038/src/prog.go:15 +0x4a
main.main()
	/tmp/sandbox1459805038/src/prog.go:10 +0x4a

Program exited.
```

```go
package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello, playground")

    defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered in f3", r)
		}
	}()

	f1()
}

func f1() {
	fmt.Println("f1 runs ok")
	f2()
}

func f2() {
	fmt.Println("f2 runs ok")

	f3()
}

func f3() {
	fmt.Println("f3 call panic")

	panic("error from f3")

	// fmt.Println("OMG!! I can't print")
}

//main ---> f1 ---> f2 ---> f3
```
