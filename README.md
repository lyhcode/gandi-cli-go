# gandi-cli-go

CLI tool for [Gandi.net](https://www.gandi.net/) API, written in Go.

## Install

```bash
go install github.com/lyhcode/gandi-cli-go/cmd/gandi@latest
```

## Quick Start

```bash
export GANDI_PAT=your-token-here
gandi domain list
```

## Usage

```bash
# Domains
gandi domain list
gandi domain info example.com
gandi domain check myname.com

# DNS Records
gandi dns list example.com
gandi dns create example.com www A 1.2.3.4
gandi dns update example.com www A --value 5.6.7.8
gandi dns delete example.com www A
gandi dns export example.com

# Email
gandi email forward list example.com
gandi email forward create example.com info dest@example.com
gandi email mailbox list example.com

# Certificates
gandi cert list
gandi cert info <cert-id>

# Organizations
gandi org list
gandi org whoami

# Output formats
gandi -o json domain list
gandi -o plain domain list
gandi -o table domain list   # default

# Sandbox
gandi --sandbox domain list
```

## Authentication

```bash
# Via environment variable
export GANDI_PAT=your-token

# Via flag
gandi --token your-token domain list

# Save to config
gandi auth login
```

## Configuration

Config file: `~/.config/gandi-cli/config.toml`

```toml
[auth]
pat = "your-token"

[defaults]
output = "table"
sharing_id = "your-org-id"
```

## License

MIT
