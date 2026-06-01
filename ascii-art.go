package main

import (
	"fmt"
	"os"
	"strings"
)

func banner(filename string) ([]string, error) {
	content := []string{}
	banner, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("wrong file name: %w", err)
	} else {
		content = strings.Split(string(banner), "\n")
	}
	return content, nil
}

func asciiArt(s string) (string, error) {
	result := []string{}
	content, err := banner("banner.txt")
	if err != nil {
		return "", err
	} else {

		argument := strings.ReplaceAll(s, "\\n", "\n")

		split := strings.Split(argument, "\n")

		for _, part := range split {

			if part == "" {
				result = append(result, "\n")
				continue
			}
			for row := 0; row < 8; row++ {
				lines := ""
				for _, cha := range part {
					index := int(cha) - 32
					start := index*9 + 1
					lines += content[start+row]
				}
				result = append(result, lines+"\n")
			}
		}
	}

	return strings.Join(result, ""), nil
}

func asciiColor(code, txt, s string) (string, error) {
	result := []string{}
	content, err := banner("banner.txt")
	if err != nil {
		return "", err
	} else {

		argument := strings.ReplaceAll(s, "\\n", "\n")

		split := strings.Split(argument, "\n")

		for _, part := range split {

			if part == "" {
				result = append(result, "\n")
				continue
			}
			for row := 0; row < 8; row++ {
				lines := ""
				
				for _, cha := range part {
					
						if strings.Contains(txt, string(cha)) {
							index := int(cha) - 32
							start := index*9 + 1
							ascii := content[start+row]
							lines += colorize2(code, ascii)
					
							} else {
								index := int(cha) - 32
								start := index*9 + 1
								lines += content[start+row]
								
							}
						}
						result = append(result, lines+"\n")
					}
		}
	}
	return strings.Join(result, ""), nil
}