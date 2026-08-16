package main

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

// Repeat 把每一行重复 n 次，保持原始顺序。
func Repeat(lines []string, n int) []string {
	if n < 1 {
		n = 1
	}
	out := make([]string, 0, len(lines)*n)
	for _, l := range lines {
		for i := 0; i < n; i++ {
			out = append(out, l)
		}
	}
	return out
}

// RepeatSep 重复时用 sep 把同一行的多次拼成一行，比如把一列数字变成 "a a a"。
func RepeatSep(lines []string, n int, sep string) []string {
	if n < 1 {
		n = 1
	}
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = l
		}
		out = append(out, strings.Join(parts, sep))
	}
	return out
}

// RepeatReader 从 reader 逐行读，边读边重复，省内存。
func RepeatReader(r io.Reader, w io.Writer, n int, sep string, re *regexp.Regexp) error {
	if n < 1 {
		n = 1
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	bw := bufio.NewWriter(w)
	defer bw.Flush()
	for sc.Scan() {
		l := sc.Text()
		if re != nil && !re.MatchString(l) {
			// 不匹配的行原样放过，只重复命中的。
			if _, err := bw.WriteString(l + "\n"); err != nil {
				return err
			}
			continue
		}
		if sep == "" {
			for i := 0; i < n; i++ {
				if _, err := bw.WriteString(l + "\n"); err != nil {
					return err
				}
			}
		} else {
			parts := make([]string, n)
			for i := range parts {
				parts[i] = l
			}
			if _, err := bw.WriteString(strings.Join(parts, sep) + "\n"); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}
