# Sneaker Size Converter

A small Go command-line tool that looks up sneaker sizes in example men's and
women's conversion tables. It converts between US, EU, UK and CM, and reports a
clear error when a size is not in the table.

## Prerequisites

- Go 1.21 or newer (standard library only)

## Usage

```bash
go run . --from us --to eu --size 10
go run . --from us --to uk --size 10.5 --gender men
go run . --from uk --to us --size 5.5 --gender women
```

Flags:

- `--from` and `--to`: one of `us`, `eu`, `uk`, `cm`
- `--size`: the numeric size to look up
- `--gender`: `men` (default) or `women`

Build a local binary if you prefer:

```bash
go build -o sneaker-size-converter .
./sneaker-size-converter --from eu --to cm --size 44
```

### Sample output

```text
$ go run . --from us --to eu --size 10
US men 10 -> EU 44

$ go run . --from uk --to us --size 5.5 --gender women
UK women 5.5 -> US 8

$ go run . --from us --to eu --size 13.5
Error: unsupported US men size 13.5; supported sizes: 6, 6.5, 7, 7.5, 8, 8.5, 9, 9.5, 10, 10.5, 11, 11.5, 12, 12.5, 13, 14, 15
exit status 1
```

Sizes must match a row exactly after trimming trailing zeros (`10.0` matches
`10`). Unsupported sizes are never interpolated or rounded to a nearby row.

