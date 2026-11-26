package handler

import (
	"strings"

	"github.com/shopspring/decimal"
)

func init() {
	funcMap["terbilang"] = terbilangRupiah
}

func terbilangRupiah(d decimal.Decimal) string {
	n := d.Abs().Round(0).IntPart()

	if n == 0 {
		return "Nol rupiah"
	}

	result := strings.Join(
		strings.Fields(terbilangBilangan(n)), " ",
	)

	if d.IsNegative() {
		result = "minus " + result
	}

	return strings.ToUpper(result[:1]) +
		result[1:] + " rupiah"
}

func terbilangBilangan(n int64) string {
	satuan := []string{
		"", "satu", "dua", "tiga", "empat",
		"lima", "enam", "tujuh", "delapan",
		"sembilan", "sepuluh", "sebelas",
	}

	switch {
	case n < 12:
		return satuan[n]
	case n < 20:
		return terbilangBilangan(n-10) + " belas"
	case n < 100:
		return terbilangBilangan(n/10) +
			" puluh " + terbilangBilangan(n%10)
	case n < 200:
		return "seratus " + terbilangBilangan(n-100)
	case n < 1000:
		return terbilangBilangan(n/100) +
			" ratus " + terbilangBilangan(n%100)
	case n < 2000:
		return "seribu " + terbilangBilangan(n-1000)
	case n < 1000000:
		return terbilangBilangan(n/1000) +
			" ribu " + terbilangBilangan(n%1000)
	case n < 1000000000:
		return terbilangBilangan(n/1000000) +
			" juta " + terbilangBilangan(n%1000000)
	default:
		return terbilangBilangan(n/1000000000) +
			" miliar " + terbilangBilangan(n%1000000000)
	}
}