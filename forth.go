package main

import (
	"fmt"
)

// High-level Forth implementation relying on Golang

type Forth struct {
	stack         stack
	env           env
	mode          mode
	compileBuffer []expression
    input         []expression
    lastCreated   word
}

func NewForth() *Forth {
	environment := env{}
	for w := range builtIns {
		environment[w] = function{isBuiltin: true}
	}
	for w, f := range builtInsImmediate {
		environment[w] = function{isBuiltin: true, isImmediate: true}
        builtIns[w] = f
	}
	return &Forth{
		stack: stack{},
		env:   environment,
	}
}

type stack []expression

func (f *Forth) push(e expression) {
	f.stack = append(f.stack, e)
}

func (f *Forth) pushN(n number) {
	f.push(expression{valueN: n, kind: numberKind})
}

func (f *Forth) pop() expression {
	n := len(f.stack)
	if n == 0 {
		panic("pop on empty stack")
	}
	e := f.stack[n-1]
	f.stack = f.stack[:n-1]
	return e
}

func (f *Forth) popN() number {
	e := f.pop()
	if e.kind != numberKind {
		panic("popN expected a number")
	}
	return e.valueN
}

func (f *Forth) popW() word {
	e := f.pop()
	if e.kind != wordKind {
		panic("popW expected a word")
	}
	return e.valueW
}

func (f *Forth) peek() expression {
	n := len(f.stack)
	if n == 0 {
		panic("peek on empty stack")
	}
	return f.stack[n-1]
}

func (f *Forth) peekAt(index int) expression {
	n := len(f.stack)
	if n <= index {
		panic("peekAt beyond stack")
	}
	return f.stack[n-index-1]
}

func (f *Forth) cut(index int) expression {
	n := len(f.stack)
	if n <= index {
		panic("cut beyond stack")
	}
	i := n - index - 1
	e := f.stack[i]
	f.stack = append(f.stack[:i], f.stack[i+1:]...)
	return e
}

func (f *Forth) takeInputExpression() expression {
    if len(f.input) == 0 {
        panic("empty input")
    }
    e, rst := f.input[0], f.input[1:]
    f.input = rst
    return e
}

type mode uint8

const (
	immediate mode = iota
	compile
)

func (f *Forth) run(program []expression) {
    f.input = program
	for len(f.input) > 0 {
        e := f.takeInputExpression()
        f.eval(e)
	}
}

func (f *Forth) eval(e expression) {
	switch f.mode {
	case immediate:
        if !f.evalWord(e) {
            f.evalNum(e)
        }
	case compile:
        fn, ok := f.env[e.valueW]
        if !ok {
            if e.kind != numberKind {
	            panic(fmt.Sprintf("unknown word %s", e.valueW))
            }
		    f.compileBuffer = append(f.compileBuffer, e)
            return
        }
        if fn.isImmediate {
            f.evalWord(e)
            return
        }
		f.compileBuffer = append(f.compileBuffer, e)
	}
}

func (f *Forth) evalNum(e expression) {
	if e.kind != numberKind {
	    panic(fmt.Sprintf("unknown word %s", e.valueW))
	}
	f.push(e)
}

func (f *Forth) evalWord(e expression) bool {
    fn, ok := f.env[e.valueW]
    if !ok {
        return false
    }
	if fn.isBuiltin {
		builtIns[e.valueW](f)
		return true
	}
	for _, e := range fn.body {
		f.eval(e)
	}
    return true
}
