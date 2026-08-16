package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
)

func main() {
	n := flag.Int("n", 2, "每行重复几次")
	sep := flag.String("sep", "", "用分隔符把重复拼成一行；空则每行各占一行")
	only := flag.String("only", "", "只重复匹配该正则的行，其余原样输出")
	flag.Parse()

	var re *regexp.Regexp
	if *only != "" {
		var err error
		re, err = regexp.Compile(*only)
		if err != nil {
			fmt.Fprintln(os.Stderr, "正则编译失败:", err)
			os.Exit(2)
		}
	}

	if err := RepeatReader(os.Stdin, os.Stdout, *n, *sep, re); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
