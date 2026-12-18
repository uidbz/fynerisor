package core3_test

import (
	"context"
	"fmt"
	"os"

	"github.com/uidbz/fynerisor/core3"
)

func Example() {
	rt, err := core3.New(core3.WithStdout(os.Stdout))
	if err != nil {
		panic(err)
	}
	out, err := rt.Run(context.Background(), `
const name = strings.upper("world");
const _ = print("hello", name);
len(name)
`, "hello.script", nil)
	fmt.Println(out, err)
	// Output:
	// hello WORLD
	// 5 <nil>
}
