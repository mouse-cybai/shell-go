package piscine

func ConcatParams(arg []string) string {
	result := ""
	// add the current word
	for i := 0; i < len(arg); i++ {
		result += arg[i]
		// new line
		if i < len(arg)-1 {
			result += "\n"
		}
	}
	return result
}

/*
Write a function that takes the arguments received in parameters and returns them as a string. The string is the result of all the arguments concatenated with a newline (\n) between.

Expected function
func ConcatParams(args []string) string {

}*/
