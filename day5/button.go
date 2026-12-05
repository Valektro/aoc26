package main

import (
	"strconv"
	"strings"
)

type Button interface {
	apply(input string) string
}

type Append struct {
	number rune
}
type Multiply struct {
	factor int
}
type Divide struct {
	denominator int
}
type Replace struct {
	from rune
	to   rune
}
type Oct struct{}
type Bksp struct{}

func (a Append) apply(input string) string {
	if input == "0" {
		return string(a.number)
	}
	return input + string(a.number)
}

func (m Multiply) apply(input string) string {
	displayed, _ := strconv.Atoi(input)
	return strconv.Itoa(displayed * m.factor)
}

func (d Divide) apply(input string) string {
	displayed, _ := strconv.Atoi(input)
	return strconv.Itoa(displayed / d.denominator)
}

func (r Replace) apply(input string) string {
	return strings.ReplaceAll(input, string(r.from), string(r.to))
}

func (o Oct) apply(input string) string {
	displayed, _ := strconv.Atoi(input)
	return string(strconv.AppendInt([]byte{}, int64(displayed), 8))
}

func (b Bksp) apply(input string) string {
	if len(input) == 1 {
		return "0"
	}
	return input[:len(input)-1]
}
