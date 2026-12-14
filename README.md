![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=flat&logo=go&logoColor=white)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/kelly-leon/envcheck)
![License](https://img.shields.io/badge/License-MIT-blue.svg)


# envcheck

Catch missing or unused environment variables before runtime. Zero config, single binary, works in any stack.

![envcheck demo](demo.png)

## Why use this?

We've all been there: you pull the latest code, run the app, and it crashes immediately because someone added a new `STRIPE_API_KEY` requirement but forgot to tell you. Or worse, it makes it to production and crashes there.

**`envcheck` solves this in 30 seconds.**

- 🛑 **Stop Production Crashes:** Catch missing environment variables in CI before code is merged.
- 🧹 **Clean Up Debt:** Find variables in your `.env.example` that are no longer used anywhere in the codebase.
- 📝 **Keep Docs Accurate:** Ensure your `.env.example` perfectly matches what the code actually needs.
- ⚡ **Zero Config:** No JSON files, no YAML setup. Just run `envcheck` in your project root. Works across JS, TS, Python, Go, Rust, and Shell.
- 🚀 **Lightning Fast:** Written in Go. Scans thousands of files in milliseconds.

## Install
    go install github.com/kelly-leon/envcheck@latest

## Usage
    envcheck              # report
    envcheck --ci         # fail CI on missing/undocumented vars
    envcheck --root ./app --example .env.sample

## GitHub Action
    - uses: kelly-leon/envcheck@v1

## License
MIT
