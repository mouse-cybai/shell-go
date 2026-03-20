package piscine

//  isValid checks (length >= 2, no duplicates, no +/-)
func isValid (base string) bool {
	bLen := 0
	for range base {
		bLen++
	}
	if bLen < 2 {
		return false
	}
	for i, r1 := range base {
		if r1 == '+' || r1 == '-' {
			return false
		}
		for j, r2 := range base {
			if i != j && r1 == r2 {
				return false
			}
		}
	}
	return true
}

func ConvertBase(nbr, baseFrom, baseTo string) string {
	// 1.validate bases
	if !isValid(baseFrom) || !isValid(baseTo) {
		return ""
	}

	resultInt := 0
	baseFromLen := 0
	for range baseFrom {
		baseFromLen++
	}

	// 2. error check, convert nbr-decimal
	for _, char := range nbr {
		index := -1
		for i, b := range baseFrom {
			if char == b {
				index = i
				break
			}
		}
		// If char not found handle error
		if index == -1 {
			return ""
		}
		resultInt = resultInt*baseFromLen + index
	}

	if resultInt == 0 {
		return string(baseTo[0])
	}

	// 3. append covert decimal
	var res []rune
	baseToLen := 0
	for range baseTo {
		baseToLen++
	}

	for resultInt > 0 {
		remainder := resultInt % baseToLen
		res = append(res, rune(baseTo[remainder])) // Fast append
		resultInt /= baseToLen
	}

	// 4. reverse slice
	for i, j := 0, len(res)-1; i < j; i, j = i+1, j-1 {
		res[i], res[j] = res[j], res[i]
	}

	return string(res)
	
}
