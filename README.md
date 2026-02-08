# envman

A simple CLI tool for managing .env files, built with Go and Cobra.

## Features

- List environment variables from .env files
- Validate .env file syntax
- Compare multiple .env files
- Merge environment variables
- Export variables to different formats

## Installation

```bash
go build -o envman .
```

## Usage

```bash
# List variables from a file
./envman list .env.development

# Get a specific variable
./envman get KEY_NAME .env

# Compare two files
./envman compare .env.development .env.production

# Validate a file
./envman validate .env

# Export to different format
./envman export .env --format json
```

## Project Structure

```
.
├── main.go          # Entry point
├── cmd/             # Command definitions
├── model/           # Domain models (EnvVar, EnvSet)
└── utils/           # Parser and validator utilities
```
