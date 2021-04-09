package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// SizeRow is one row of a sneaker size conversion table.
type SizeRow struct {
	US string
	EU string
	UK string
	CM string
}

// SizeTable is a named example conversion table.
type SizeTable struct {
	Gender string
	Rows   []SizeRow
}

