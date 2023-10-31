package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("sneaker-size-converter", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	from := flags.String("from", "", "source size system: us, eu, uk or cm")
	to := flags.String("to", "", "target size system: us, eu, uk or cm")
	size := flags.String("size", "", "size to convert, e.g. 10 or 42.5")
	gender := flags.String("gender", "men", "size chart: men or women")
	all := flags.Bool("all", false, "show every unit for the size")
	tableFlag := flags.Bool("table", false, "print the full size chart")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(stdout, "Usage: sneaker-size-converter --from us --to eu --size 10 [--gender men] [--all] [--table]")
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}

	if *tableFlag {
		if *from != "" || *to != "" || *size != "" {
			return fmt.Errorf("--table does not use --from, --to or --size")
		}
		table, err := tableFor(*gender)
		if err != nil {
			return err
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
		for _, unit := range []string{"us", "eu", "uk", "cm"} {
			if unit == fromUnit {
				continue
			}
			value, _ := normalizeSize(sizeValue(row, unit))
			parts = append(parts, strings.ToUpper(unit)+" "+value)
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
	converted, err := Convert(*gender, *from, *to, *size)
	if err != nil {
		return err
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
