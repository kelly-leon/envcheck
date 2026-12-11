![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=flat&logo=go&logoColor=white)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/kelly-leon/envcheck)
![License](https://img.shields.io/badge/License-MIT-blue.svg)

# envcheck

Catch missing or unused environment variables before runtime. Zero config, single binary, works in any stack.

## Install
    go install github.com/kelly-leon/envcheck@latest

## Usage
    envcheck              # report
    envcheck --ci         # fail CI on missing/undocumented vars
    envcheck --root ./app --example .env.sample

## GitHub Action
    - uses: yourname/envcheck@v1

## License
MIT
