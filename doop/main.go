package main

import (
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) != 3 {
		return
	}

	val1, ok1 := atoi(args[0])
	val2, ok2 := atoi(args[2])
	op := args[1]

	if !ok1 || !ok2 {
		return
	}

	var res int64
	switch op {
	case "+":
		res = val1 + val2
		if (val2 > 0 && val1 > 9223372036854775807-val2) || (val2 < 0 && val1 < -9223372036854775808-val2) {
			return
		}
	case "-":
		res = val1 - val2
		if (val2 < 0 && val1 > 9223372036854775807+val2) || (val2 > 0 && val1 < -9223372036854775808+val2) {
			return
		}
	case "*":
		if val1 != 0 && (val1*val2)/val1 != val2 {
			return
		}
		res = val1 * val2
	case "/":
		if val2 == 0 {
			os.Stdout.WriteString("No division by 0\n")
			return
		}
		res = val1 / val2
	case "%":
		if val2 == 0 {
			os.Stdout.WriteString("No modulo by 0\n")
			return
		}
		res = val1 % val2
	default:
		return
	}
	os.Stdout.WriteString(itoa(res) + "\n")
}

func atoi(s string) (int64, bool) {
	var n int64
	var sign int64 = 1
	if s == "" { return 0, false }
	if s[0] == '-' {
		sign = -1
		s = s[1:]
	} else if s[0] == '+' {
		s = s[1:]
	}
	if s == "" { return 0, false }
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		digit := int64(r - '0')
		// Check for overflow during parsing
		if sign == 1 && (n > 9223372036854775807/10 || (n == 9223372036854775807/10 && digit > 7)) {
			return 0, false
		}
		if sign == -1 && (n > 9223372036854775808/10 || (n == 9223372036854775808/10 && digit > 8)) {
			return 0, false
		}
		n = n*10 + digit
	}
	return n * sign, true
}

func itoa(n int64) string {
	if n == 0 { return "0" }
	if n == -9223372036854775808 { return "-9223372036854775808" }
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	res := ""
	for n > 0 {
		res = string(byte(n%10)+'0') + res
		n /= 10
	}
	return sign + res
}
