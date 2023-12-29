package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type conversionJSON struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Gender    string `json:"gender"`
	Size      string `json:"size"`
	Matched   string `json:"matched,omitempty"`
	Converted string `json:"converted"`
}

type allConversionJSON struct {
	From        string            `json:"from"`
	Gender      string            `json:"gender"`
	Size        string            `json:"size"`
	Conversions map[string]string `json:"conversions"`
}

type tableRowJSON struct {
	US string `json:"us"`
	EU string `json:"eu"`
	UK string `json:"uk"`
	CM string `json:"cm"`
}

type tableJSON struct {
	Gender string         `json:"gender"`
	Rows   []tableRowJSON `json:"rows"`
}

func writeJSON(stdout io.Writer, value interface{}) error {
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return fmt.Errorf("could not write JSON: %w", err)
	}
	return nil
}

func tableAsJSON(table SizeTable) tableJSON {
	rows := make([]tableRowJSON, 0, len(table.Rows))
	for _, row := range table.Rows {
		rows = append(rows, tableRowJSON{
			US: row.US,
			EU: row.EU,
			UK: row.UK,
			CM: row.CM,
		})
	}
	return tableJSON{Gender: table.Gender, Rows: rows}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("sneaker-size-converter", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	from := flags.String("from", "", "source size system: us, eu, uk or cm")
	to := flags.String("to", "", "target size system: us, eu, uk or cm")
	size := flags.String("size", "", "size to convert, e.g. 10 or 42.5")
	gender := flags.String("gender", "men", "size chart: men or women")
	all := flags.Bool("all", false, "show every unit for the size")
	tableFlag := flags.Bool("table", false, "print the full size chart")
	jsonOut := flags.Bool("json", false, "print the result as JSON")
	nearest := flags.Bool("nearest", false, "use the closest listed size")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(stdout, "Usage: sneaker-size-converter --from us --to eu --size 10 [--gender men] [--all] [--table] [--json] [--nearest]")
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if *nearest && (*all || *tableFlag) {
		return fmt.Errorf("--nearest cannot be used with --all or --table")
	}

	if *tableFlag {
		if *from != "" || *to != "" || *size != "" {
			return fmt.Errorf("--table does not use --from, --to or --size")
		}
		table, err := tableFor(*gender)
		if err != nil {
			return err
		}
		if *jsonOut {
			return writeJSON(stdout, tableAsJSON(table))
		}
		printTable(stdout, table)
		return nil
	}

	if *all {
		if *from == "" || *size == "" {
			return fmt.Errorf("--all needs --from and --size")
		}
		table, err := tableFor(*gender)
		if err != nil {
			return err
		}
		row, err := ConvertAll(*gender, *from, *size)
		if err != nil {
			return err
		}
		fromUnit, err := normalizeUnit(*from)
		if err != nil {
			return err
		}
		normalizedSize, err := normalizeSize(*size)
		if err != nil {
			return err
		}
		parts := []string{}
		conversions := map[string]string{}
		for _, unit := range []string{"us", "eu", "uk", "cm"} {
			if unit == fromUnit {
				continue
			}
			value, _ := normalizeSize(sizeValue(row, unit))
			parts = append(parts, strings.ToUpper(unit)+" "+value)
			conversions[unit] = value
		}
		if *jsonOut {
			return writeJSON(stdout, allConversionJSON{
				From:        fromUnit,
				Gender:      table.Gender,
				Size:        normalizedSize,
				Conversions: conversions,
			})
		}
		fmt.Fprintf(stdout, "%s %s %s -> %s\n",
			strings.ToUpper(fromUnit), table.Gender, normalizedSize,
			strings.Join(parts, ", "),
		)
		return nil
	}

	if *from == "" || *to == "" || *size == "" {
		return fmt.Errorf("--from, --to and --size are required")
	}

	table, err := tableFor(*gender)
	if err != nil {
		return err
	}
	fromUnit, err := normalizeUnit(*from)
	if err != nil {
		return err
	}
	toUnit, err := normalizeUnit(*to)
	if err != nil {
		return err
	}
	normalizedSize, err := normalizeSize(*size)
	if err != nil {
		return err
	}
	if *nearest {
		matched, converted, err := NearestConvert(*gender, *from, *to, *size)
		if err != nil {
			return err
		}
		if *jsonOut {
			return writeJSON(stdout, conversionJSON{
				From:      fromUnit,
				To:        toUnit,
				Gender:    table.Gender,
				Size:      normalizedSize,
				Matched:   matched,
				Converted: converted,
			})
		}
		fmt.Fprintf(stdout, "%s %s %s -> nearest %s %s -> %s %s\n",
			strings.ToUpper(fromUnit), table.Gender, normalizedSize,
			strings.ToUpper(fromUnit), matched, strings.ToUpper(toUnit), converted,
		)
		return nil
	}
	converted, err := Convert(*gender, *from, *to, *size)
	if err != nil {
		return err
	}

	if *jsonOut {
		return writeJSON(stdout, conversionJSON{
			From:      fromUnit,
			To:        toUnit,
			Gender:    table.Gender,
			Size:      normalizedSize,
			Converted: converted,
		})
	}
	fmt.Fprintf(stdout, "%s %s %s -> %s %s\n",
		strings.ToUpper(fromUnit), table.Gender, normalizedSize,
		strings.ToUpper(toUnit), converted,
	)
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout, io.Discard); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
