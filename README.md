# 🐵 Monkey Interpreter in Go

A full interpreter for the custom programming language written in Go.

This project helped me explore the internals of how programming languages are built — from source code to evaluation — using Go.

---

## 📘 What is this Language?

It is a simple, dynamic, interpreted language designed for educational purposes. It features:

- First-class functions
- Lexical scoping
- Closures
- Integers, Booleans, Strings
- Arrays, Hashes
- Built-in functions
- A REPL for interactive coding

---

## 🛠️ Features Implemented

| Component        | Description |
|------------------|-------------|
| **Lexer**        | Tokenizes the raw source code into a stream of tokens. |
| **Parser**       | Builds an Abstract Syntax Tree (AST) using recursive descent parsing. |
| **AST**          | Data structure representing the program in tree form. |
| **Evaluator**    | Traverses the AST to evaluate expressions and execute statements. |
| **Environment**  | Handles variable bindings, scope resolution, and closures. |
| **REPL**         | Interactive Read-Eval-Print Loop that interprets Monkey code live. |

---

## 🚀 Getting Started

### Prerequisites

- Go 1.18+ installed on your machine

### Run the REPL

```bash
go run main.go
```

## What you can do

```bash
>> let add = fn(x, y) { x + y; };
>> add(2, 3);
5

let newAdder = fn(x) {
  fn(y) { x + y };
};

let addTwo = newAdder(2);
addTwo(5);
7
```

