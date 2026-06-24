# How - AI Shell Assistant

An intelligent shell assistant that helps you with commands, explanations, and code generation directly from your terminal. `how` is context-aware — it understands your current directory, recent commands, and environment to give you relevant answers.

## Quick Start

```bash
# Clone and build
git clone https://github.com/Codilas/how.git
cd how
make install

# Setup (configure AI provider)
how setup

# Start using
how "how to find large files?"
how write a Python function to validate emails
```

## Requirements

- **Go 1.22+** (to build from source)
- An API key for a supported AI provider (see [Configuration](#configuration))

## Features

- **Context-aware AI assistance** - Understands your current directory, recent commands, and environment
- **Multiple input methods** - Natural prompts, command explanations, code generation
- **Conversation memory** - Remembers context across related questions
- **Command integration** - Suggests and optionally runs commands
- **Streaming responses** - Get answers as they're generated with `--stream`
- **Rich formatting** - Syntax highlighting, structured output

## Installation

### Quick Install
```bash
curl -sSL https://raw.githubusercontent.com/Codilas/how/main/scripts/install.sh | sh
```

### From Source
```bash
git clone https://github.com/Codilas/how.git
cd how
make install          # installs to ~/.local/bin
# or
make install-system   # installs to /usr/local/bin (requires sudo)
```

After installing, make sure the install location is on your `PATH`.

## Configuration

Run the interactive setup wizard to choose a provider and store your API key:

```bash
how setup
```

Configuration is stored at `~/.config/how/config.yaml`. You can point to a
different file with the `--config` flag.

### Supported Providers

| Provider            | Status              |
| ------------------- | ------------------- |
| Anthropic (Claude)  | ✅ Available        |
| OpenAI (GPT)        | 🚧 Planned          |
| Local models        | 🚧 Planned          |

Inspect what a configured provider supports with:

```bash
how providers list
how providers test
how providers capabilities <provider>
```

## Usage Examples

```bash
# Ask questions
how explain kubernetes pods
how what is the difference between TCP and UDP

# Generate code
how write a bash script to backup MySQL
how create a Python function to parse JSON

# Get command help
how find files larger than 1GB
how what is best way to check memory usage

# Context-aware assistance
cd my-project/
how "how do I deploy this?"
```

## Command Reference

| Command                          | Description                                    |
| -------------------------------- | ---------------------------------------------- |
| `how [prompt...]`                | Ask a question or request code/commands        |
| `how setup`                      | Interactive setup wizard                        |
| `how install`                    | Set up shell integration                        |
| `how providers list`             | List available providers                        |
| `how providers test`             | Test provider connectivity                      |
| `how providers capabilities`     | Show a provider's capabilities                  |
| `how history`                    | Show recent conversation history                |
| `how history clear`              | Clear stored conversation history               |

### Global Flags

| Flag                | Alias | Description                                       |
| ------------------- | ----- | ------------------------------------------------- |
| `--config <path>`   |       | Config file (default `$HOME/.config/how/config.yaml`) |
| `--provider <name>` | `-p`  | AI provider to use for this invocation            |
| `--stream`          | `-s`  | Stream the response as it's generated             |
| `--verbose`         | `-v`  | Verbose output                                    |
| `--version`         | `-V`  | Show version                                      |

## Development

```bash
# Setup development environment
make setup-dev

# Build and test
make build
make test
make test-race    # run tests with the race detector

# Lint and format
make lint
make fmt

# Run in development mode (race-enabled build)
make dev
./bin/how "test prompt"
```

## License

MIT License - see [LICENSE](LICENSE) file.
