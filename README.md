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
go run . --from us --size 10 --all
go run . --table --gender women
go run . --from us --to eu --size 10.3 --nearest
go run . --from us --to eu --size 10 --json
go run . --from us --size 10 --all --json
go run . --table --gender women --json
```

Flags:

- `--from` and `--to`: one of `us`, `eu`, `uk`, `cm`
- `--size`: the numeric size to look up
- `--gender`: `men` (default) or `women`
- `--all`: show every other unit for `--from` and `--size` at once
- `--table`: print the full chart; cannot be combined with `--from`, `--to` or
  `--size`
- `--nearest`: use the closest listed size when the exact size is missing;
  cannot be combined with `--all` or `--table`
- `--json`: print the conversion, `--all` result or `--table` chart as JSON

Build a local binary if you prefer:

```bash
go build -o sneaker-size-converter .
./sneaker-size-converter --from eu --to cm --size 44
```

### Sample output

```text
$ go run . --from us --to eu --size 10
US men 10 -> EU 44

$ go run . --from us --to eu --size 10.3 --nearest
US men 10.3 -> nearest US 10.5 -> EU 44.5

$ go run . --from uk --to us --size 5.5 --gender women
UK women 5.5 -> US 8

$ go run . --from us --size 10 --all
US men 10 -> EU 44, UK 9, CM 28

$ go run . --from us --to eu --size 10 --json
{
  "from": "us",
  "to": "eu",
  "gender": "men",
  "size": "10",
  "converted": "44"
}

$ go run . --table --gender women
Women's size chart
US    EU    UK   CM
5     35.5  2.5  22
5.5   36    3    22.5
...
12    44.5  9.5  29

$ go run . --from us --to eu --size 13.5
Error: unsupported US men size 13.5; supported sizes: 6, 6.5, 7, 7.5, 8, 8.5, 9, 9.5, 10, 10.5, 11, 11.5, 12, 12.5, 13, 14, 15
exit status 1
```

Sizes must match a row exactly after trimming trailing zeros (`10.0` matches
`10`). Unsupported sizes are not interpolated or rounded unless `--nearest` is
given. With `--nearest`, a tie between two listed sizes picks the smaller one.
JSON unit keys are lowercase; a nearest-size result also includes `matched`.

## Example conversion tables

These are illustrative, compiled from commonly published Nike-style charts.
They are not official or universal.

### Men

| US | EU | UK | CM |
| --- | --- | --- | --- |
| 6 | 38.5 | 5 | 24 |
| 6.5 | 39 | 5.5 | 24.5 |
| 7 | 40 | 6 | 25 |
| 7.5 | 40.5 | 6.5 | 25.5 |
| 8 | 41 | 7 | 26 |
| 8.5 | 42 | 7.5 | 26.5 |
| 9 | 42.5 | 8 | 27 |
| 9.5 | 43 | 8.5 | 27.5 |
| 10 | 44 | 9 | 28 |
| 10.5 | 44.5 | 9.5 | 28.5 |
| 11 | 45 | 10 | 29 |
| 11.5 | 45.5 | 10.5 | 29.5 |
| 12 | 46 | 11 | 30 |
| 12.5 | 47 | 11.5 | 30.5 |
| 13 | 47.5 | 12 | 31 |
| 14 | 48.5 | 13 | 32 |
| 15 | 49.5 | 14 | 33 |

### Women

| US | EU | UK | CM |
| --- | --- | --- | --- |
| 5 | 35.5 | 2.5 | 22 |
| 5.5 | 36 | 3 | 22.5 |
| 6 | 36.5 | 3.5 | 23 |
| 6.5 | 37.5 | 4 | 23.5 |
| 7 | 38 | 4.5 | 24 |
| 7.5 | 38.5 | 5 | 24.5 |
| 8 | 39 | 5.5 | 25 |
| 8.5 | 40 | 6 | 25.5 |
| 9 | 40.5 | 6.5 | 26 |
| 9.5 | 41 | 7 | 26.5 |
| 10 | 42 | 7.5 | 27 |
| 10.5 | 42.5 | 8 | 27.5 |
| 11 | 43 | 8.5 | 28 |
| 11.5 | 44 | 9 | 28.5 |
| 12 | 44.5 | 9.5 | 29 |

## Tests

```bash
go test ./...
go vet ./...
```

## Limitations

- Fit varies by brand, model, width and even colorway; a Nike men's 10 is not
  guaranteed to match another brand's EU 44.
- Only the listed sizes are supported. Half sizes missing from the table (for
  example US men's 13.5) return an error unless `--nearest` is used, and
  `--nearest` is a simple closest-value guess rather than an official fit.
- `--all` and `--table` read from the same hard-coded tables, so they are only
  as complete as the chart above.
- CM values are approximate foot-length references, not precise last lengths.
- No kids' sizes, width letters or unisex-specific charts are included.
- Tables are hard-coded in `converter.go`; edit them there if your reference
  chart differs.
