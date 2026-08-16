package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Bz-Lxt/strset"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: strset item [item...]")
		os.Exit(1)
	}
	s := strset.New()
	for _, arg := range os.Args[1:] {
		if err := s.Add(arg); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Println(strings.Join(s.Members(), " "))
}
