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
