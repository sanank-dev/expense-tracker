# Expense Tracker

A command-line expense tracker written in **Go**. Add, view, and summarize your expenses straight from the terminal, with data persisted to a local file so it survives between runs.

## Features

- Add an expense with a description and amount
- List all recorded expenses
- Delete an expense by its ID
- View a total summary of all expenses
- View a summary for a specific month
- Local file persistence (no database required to run)

## Tech Stack

- **Language:** Go
- **Storage:** local file (JSON)
- **Dependencies:** Go standard library only

## Getting Started

### Prerequisites

- [Go](https://go.dev/dl/) 1.21 or newer installed

### Installation

```bash
git clone https://github.com/sanank-dev/expense-tracker.git
cd expense-tracker
go build -o expense-tracker
```

You can also run it directly without building:

```bash
go run . <command>
```

## Usage

> Adjust the flags below to match your actual implementation.

```bash
# Add an expense
expense-tracker add --description "Lunch" --amount 500

# List all expenses
expense-tracker list

# Delete an expense by ID
expense-tracker delete --id 1

# Total summary
expense-tracker summary

# Summary for a specific month (e.g. August)
expense-tracker summary --month 8
```

## What I Learned

- Structuring a Go CLI into clear, separate commands
- Reading and writing JSON to a local file for persistence
- Input parsing, validation, and error handling
- Working with dates and aggregating data for summaries

## Author

**Muhammad Sanan** — Backend Developer | Golang | DevOps Enthusiast
[GitHub](https://github.com/sanank-dev) · [LinkedIn](https://www.linkedin.com/in/sanan-dev)
