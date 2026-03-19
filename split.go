package piscine

func Split(s, sep string) []string {
	var results []string
	n := len(s)
	m := len(sep)
	if m == 0 {
		return []string{s}
	}
	start := 0
	// loop string
	for i := 0; i <= n-m; {
		//window has operator
		if s[i:i+m] == sep {
			results = append(results, s[start:i])
			start = i + m
			i += m
		} else {
			i++
		}
	}
	results = append(results, s[start:])
	return results
}

/*
Write a function that receives a string and a separator and returns a slice of strings that results of splitting the string s by the separator sep.

*/
