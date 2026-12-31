package main

import (
	"errors"
	"fmt"
	"strings"
)

// checkExpression tests the form of an SPDX expression:
// ids, "+", WITH exception, AND, OR and brackets.
func checkExpression(expr string) error {
	toks := strings.Fields(strings.ReplaceAll(strings.ReplaceAll(expr, "(", " ( "), ")", " ) "))
	pos := 0
	peek := func() string {
		if pos < len(toks) {
			return toks[pos]
		}
		return ""
	}
	isOp := func(s string) bool { u := strings.ToUpper(s); return u == "AND" || u == "OR" || u == "WITH" }
	var sum func() error
	term := func() error {
		t := peek()
		switch {
		case t == "":
			return errors.New("something is missing at the end")
		case t == "(":
			pos++
			if err := sum(); err != nil {
				return err
			}
			if peek() != ")" {
				return errors.New("a bracket is not closed")
			}
			pos++
			return nil
		case t == ")" || isOp(t):
			return fmt.Errorf("a license id is missing before %q", t)
		}
		pos++
		if strings.ToUpper(peek()) == "WITH" {
			pos++
			if e := peek(); e == "" || e == "(" || e == ")" || isOp(e) {
				return errors.New("WITH needs the name of an exception")
			}
			pos++
		}
		return nil
	}
	sum = func() error {
		if err := term(); err != nil {
			return err
		}
		for up := strings.ToUpper(peek()); up == "AND" || up == "OR"; up = strings.ToUpper(peek()) {
			pos++
			if err := term(); err != nil {
				return err
			}
		}
		return nil
	}
	if err := sum(); err != nil {
		return err
	}
	if pos < len(toks) {
		return fmt.Errorf("AND or OR is missing before %q", toks[pos])
	}
	return nil
}
