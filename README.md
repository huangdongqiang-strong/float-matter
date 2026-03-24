# Float Formatter

Windows command-line tool that rewrites JSON floating-point numbers to 2 decimal places.

## What it does

- Reads JSON from a file or `stdin`
- Formats floating-point numbers as JSON numbers with exactly 2 decimal places
- Writes to a new file automatically when `-i` is provided
- Builds a standalone `jsonfix.exe` through GitHub Actions, so no Python runtime is needed

## Files in this repository

- `main.go`: Go implementation of the formatter
- `go.mod`: Go module definition required by GitHub Actions
- `.github/workflows/build.yml`: GitHub Actions workflow that builds `jsonfix.exe`

## Usage after download

```powershell
jsonfix.exe -i input.json
jsonfix.exe -i input.json -o output.json
type input.json | jsonfix.exe
jsonfix.exe -i input.json -all
```

## GitHub upload steps

1. Create a new empty GitHub repository.
2. Upload `main.go`, `go.mod`, `README.md`, and `.github/workflows/build.yml`.
3. Commit directly to the `main` branch.
4. Open GitHub Actions and wait for the `Build Windows exe` workflow to finish.
5. Download the `jsonfix-windows-amd64` artifact and extract `jsonfix.exe`.

## Notes

- By default, integers stay integers.
- Use `-all` if you want integers written as `1.00` too.
- The output stays valid JSON.