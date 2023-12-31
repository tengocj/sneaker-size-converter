# Sneaker Size Converter

Small command-line converter between US, EU, UK and CM sizes. The tables are
rough men's and women's charts based on common Nike sizes, not official ones.

```bash
go run . --from us --to eu --size 10
go run . --from us --size 10 --all
go run . --table --gender women
```

`--gender` defaults to `men`. `--all` shows the other three units, `--table`
prints the whole chart, and `--json` works with either (or a normal
conversion).

If a size isn't in the chart, it errors unless you add `--nearest`, which
picks the closest listed size (ties go to the smaller one).

Sizes need to match a chart row exactly, so `10.0` works like `10`. Fit varies
by brand and model, so check the brand's chart before spending money. Tests:
`go test ./...`.
