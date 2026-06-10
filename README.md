# JSONGEN

> **JSON to Code Generator** – Generate type-safe structs, types, and models from JSON in multiple languages.

`jsongen` is a CLI tool that converts JSON data into strongly-typed code structures (Go structs, TypeScript types/interfaces, Python dataclasses, etc.), speeding up development by automating boilerplate model generation.

---

## 🧉 Motivation

`jsongen` was created to solve the problem of manually writing boilerplate code for JSON models in multiple languages. By automating this process, developers can focus on building features rather than writing repetitive code.

## ✨ Features

- **Multi-language support**: Generate code in Go, TypeScript, Python, and more (extensible).
- **Flexible input**: Read from a JSON file or directly from clipboard.
- **Customizable output**: Save to a file or print directly to the terminal.
- **Fast & lightweight**: Built in Go for performance.
- **Developer-first**: Simple, intuitive CLI designed for daily use.

## ⚡️ Quick Start

Install `jsongen` using Go:

```bash
go install https://github.com/Johjoh-6/jsongen
# and run 
make install
```
> This will install `jsongen` to your `$HOME/bin` directory. And add it to your `$PATH`.

Once installed, you can run `jsongen` from the terminal.

```bash
jsongen generate -input data.json -lang go -output models.go
```

---

## 📦 Installation

### Using Go (Recommended)

```bash
go install https://github.com/Johjoh-6/jsongen```

### From Source

```bash
git clone https://github.com/Johjoh-6/jsongen.git
cd jsongen
# Build the binary
go build -o jsongen
# Or with Make
make build
# Or install to your $HOME/bin
make install
```

<!--### Manual Download

Download the pre-built binary for your platform from the [releases page](#) and place it in your `PATH`.-->

---

## Usage

### Commands


| Command                      | Description                          |
| ---------------------------- | ------------------------------------ |
| `jsongen generate`           | Generate code from JSON              |
| `jsongen help`               | Show help for a command              |
| `jsongen list`               | List all supported languages         |
| `jsongen set-default <lang>` | Set default language for future runs |


### Basic Command

```bash
jsongen generate -input data.json -lang go -output models.go
```

### From Clipboard

```bash
# Paste JSON from clipboard (no -input flag)
jsongen generate -lang ts -output types.ts
```

### Print to Terminal

```bash
# Omit -output to print result to stdout
jsongen generate -input data.json -lang python
```

### Set Default Language

```bash
jsongen set-default ts
```

> This command sets the default language for future runs. It saves the language preference in your config file placed in `~/.jsongen/default_lang`.

---

## 📖 Examples

### Generate Go Structs

Given `data.json`:

```json
{
  "user": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "is_active": true
  }
}
```

Run:

```bash
jsongen generate -input data.json -lang go -output models.go
```

Output (`models.go`):

```go
package models

type User struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	IsActive bool   `json:"is_active"`
}
```

### Generate TypeScript Types

```bash
jsongen generate -input data.json -lang ts -output types.ts
```

Output (`types.ts`):

```typescript
export interface User {
  id: number;
  name: string;
  email: string;
  is_active: boolean;
}
```

### Generate Python Dataclasses

```bash
jsongen generate -input data.json -lang python -output models.py
```

Output (`models.py`):

```python
from dataclasses import dataclass

@dataclass
class User:
    id: int
    name: str
    email: str
    is_active: bool
```

---

## 🌍 Supported Languages


| Language   | Flag   | Output Type       |
| ---------- | ------ | ----------------- |
| Go         | `go`   | Structs with tags |
| TypeScript | `ts`   | Interfaces/Types  |
| Python     | `py`   | Dataclasses       |
| Java       | `java` | Classes           |
| Rust       | `rs`   | Structs           |
| Swift      | `swift`| Structs           |


---

## 📌 Options


| Flag      | Description                                | Required | Default   |
| --------- | ------------------------------------------ | -------- | --------- |
| `-input`  | Path to JSON file (or omit for clipboard)  | No       | Clipboard |
| `-lang`   | Target language (see table above)          | No       | go*       |
| `-output` | Output file path (omit to print to stdout) | No       | stdout    |
| `-pretty` | Pretty-print the output code               | No       | false     |


*Default can be changed using `jsongen set-default <lang>`

---

## 🔧 CI/CD

We use CI on pull requests to the `main` branch. This will trigger:

- **Go test**: Runs all unit and integration tests
- **GoSec**: Security scanning for vulnerabilities
- **Style checks**: `go fmt` for formatting and `staticcheck` for static analysis
- **Build**: Compiles the package and creates downloadable CLI binaries for release

---

## 🛠️ Roadmap

- Custom template support
- Configuration file for defaults
- Nullable/optional field detection
- Enum generation
- Plugin system for new languages
- Easy installation via `github`

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request
