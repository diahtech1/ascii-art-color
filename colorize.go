package main

func colorize(colorcode, text string) string {
	return "\033[" + HSLColors[colorcode] + "m" + text + "\033[0m"
}

func colorize2(colorcode, text string) string {
	result := "\033[" + HSLColors[colorcode] + "m" + text + "\033[0m"
	return result
}
