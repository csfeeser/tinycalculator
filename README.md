# Calculator Break Lab

A tiny Go calculator repo designed for SAAYN demos and failure-recovery labs.

## Why this repo exists

This project is intentionally tiny so a learner can:
- scan it quickly with SAAYN
- understand every node with their own eyes
- make a change that obviously breaks behavior
- recover using backups or git

## Project layout

- `main.go` runs a simple example
- `calc/calculator.go` contains the core nodes SAAYN should scan
- `calc/calculator_test.go` makes breakage obvious fast

## Good demo targets

- `Add`
- `Subtract`
- `Divide`
- `IsEven`
- `Calculate`

## Easy ways to break it on purpose

- Change `Add` so it subtracts
- Change `Divide` to stop checking for divide-by-zero
- Change `Calculate` so `multiply` routes to `Add`

## Verify behavior

Run:

```bash
go test ./...
go run .
```
