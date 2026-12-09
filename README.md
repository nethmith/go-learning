# go-learning 🐹

My hands-on journey learning **Go (Golang)** from scratch, starting at the basics and working up to building microservices.

I'm a full-stack developer (React, TypeScript, Node.js) learning Go so I can build backend microservices. Everything I learn here goes straight into my main project, **[Vehicle Care](https://github.com/nethmith/vehicle-care)**: a vehicle documents and service reminder app built with **Flutter + Go microservices + Google Cloud Platform**.

Each lesson has:
- `examples/`: the code from the lesson, typed out and run by hand
- `exercise/`: my own solution to the lesson's exercise

The exercises use vehicle-related examples (plate numbers, mileage, license expiry and so on), so they connect to the Vehicle Care project.

---

## 🗺️ Learning Roadmap

### Part 1: Go Fundamentals

| # | Lesson | Topics | Status |
|---|---|---|---|
| 01 | [Variables & Functions](./lesson-01-variables-functions) | `var` vs `:=`, basic types, zero values, constants, functions, multiple return values, packages & exported names | ✅ Done |
| 02 | [Flow Control](./lesson-02-flow-control) | `if` / `else`, `if` with a short statement, `for` (Go's only loop), `break` / `continue`, `switch` (including the condition-less form) | ✅ Done |
| 03 | Structs, Slices & Maps | Custom types with `struct`, slices (dynamic arrays), maps (key/value) | ⏳ Next |
| 04 | Methods, Pointers & Errors | Methods on structs, pointers (`*`, `&`), the `error` type, `if err != nil` pattern, `defer` | 🔜 |

### Part 2: Intermediate Go

| # | Lesson | Topics | Status |
|---|---|---|---|
| 05 | Interfaces | Implicit interfaces, polymorphism, the empty interface | 🔜 |
| 06 | Packages & Modules | Organizing code into packages, `go.mod`, third-party dependencies | 🔜 |
| 07 | Testing | `testing` package, table-driven tests, `go test` | 🔜 |
| 08 | Concurrency | Goroutines, channels, `sync.WaitGroup`, `select` | 🔜 |

### Part 3: Building Web Services

| # | Lesson | Topics | Status |
|---|---|---|---|
| 09 | HTTP Server | `net/http`, handlers, routing, JSON encoding/decoding | 🔜 |
| 10 | REST API with a Database | CRUD endpoints, PostgreSQL, environment config | 🔜 |
| 11 | Microservices | Service-to-service communication (REST / gRPC), Docker | 🔜 |
| 12 | Deploying to GCP | Cloud Run, Cloud SQL, Pub/Sub | 🔜 |

> From Part 3 onwards, most of the learning happens directly inside the **Vehicle Care** project.

---

## ▶️ How to Run

Requires [Go](https://go.dev/dl/) installed.

```bash
git clone https://github.com/nethmith/go-learning.git
cd go-learning

# Run any example or exercise by its folder path
go run ./lesson-01-variables-functions/examples/variables
go run ./lesson-01-variables-functions/examples/functions
go run ./lesson-01-variables-functions/exercise

go run ./lesson-02-flow-control/examples/if
go run ./lesson-02-flow-control/examples/for
go run ./lesson-02-flow-control/examples/switch
go run ./lesson-02-flow-control/exercise
```

> Each runnable program lives in its own folder, because Go allows only one `func main()` per package.

---

## 📝 Key Notes So Far

**Lesson 01: Variables & Functions**
- Types come *after* the name: `var year int = 2018`
- `:=` declares and infers the type, but only inside functions
- No `undefined`: unset variables get a **zero value** (`0`, `""`, `false`)
- Unused variables are a **compile error**
- Functions can return **multiple values**: `status, ok := licenseStatus(30)`
- **Capitalized** names are exported (public); lowercase names are package-private
- Watch boundary values in conditions (`< 0` vs `<= 0`)

**Lesson 02: Flow Control**
- No parentheses around conditions (`if daysLeft < 0 {`), but the braces are **required**
- `else` must sit on the same line as the closing `}`
- `if` can declare a variable that only lives inside it: `if km := 92000; km >= 90000 { ... }` (the same shape as `if err := ...; err != nil`)
- `for` is the **only** loop: classic three-part, condition-only (Go's `while`), and `for { }` with `break`
- `continue` skips the rest of the current round
- `switch` needs **no `break`**: the first matching case runs and then it stops
- One `case` can match several values: `case "petrol", "hybrid":`
- A `switch` with no condition replaces a long `if` / `else if` chain: the first `true` case wins, so order matters
- `go vet ./...` catches mistakes the compiler allows (e.g. a redundant `\n` in `Println`), and `Printf` gives full control over output formatting
- Test **every** branch (`default` and each `case`), not just the common path

---

## 📚 Resources

- [A Tour of Go](https://go.dev/tour)
- [Go by Example](https://gobyexample.com)
- *Golang Tutorial for Beginners*: TechWorld with Nana (YouTube)
- [Exercism – Go Track](https://exercism.org/tracks/go)

---

## 👩‍💻 About Me

**Nethmi Herath**: Software Engineering undergraduate at SLIIT and full-stack developer.

🌐 [Portfolio](https://nethmiherath.vercel.app/) · 💼 [LinkedIn](https://www.linkedin.com/in/nethmith) · 🐙 [GitHub](https://github.com/nethmith)
