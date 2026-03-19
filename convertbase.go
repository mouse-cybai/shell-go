package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	resultInt := 0
	baseFromLen := len(baseFrom)

	for _, char := range nbr {
		index := -1
		for i, b := range baseFrom {
			if char == b {
				index = i
				break
			}
		}
		resultInt = resultInt*baseFromLen + index
	}

	if resultInt == 0 {
		return string(baseTo[0])
	}

	var res []rune
	baseToLen := len(baseTo)

	for resultInt > 0 {
		remainder := resultInt % baseToLen
		res = append([]rune{rune(baseTo[remainder])}, res...)
		resultInt /= baseToLen
	}

	return string(res)
}
