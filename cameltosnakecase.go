package main

import "fmt"

func CamelToSnake(s string) string {
	// 1. Empty string -> return empty
	if len(s) == 0 {
		return ""
	}

	// 2. Validate characters and camelCase rules:
	//    - only letters A-Z or a-z allowed
	//    - string must not end with an uppercase letter
	//    - no two adjacent uppercase letters
	//    - must contain at least one uppercase letter (otherwise not camelCase)
	hasUpper := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		// check letter
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return s // contains non-letter -> not camelCase, return unchanged
		}
		// check last char not uppercase
		if i == len(s)-1 {
			if c >= 'A' && c <= 'Z' {
				return s // ends with uppercase -> invalid camelCase
			}
		}
		// check adjacent uppercase and record presence of uppercase
		if c >= 'A' && c <= 'Z' {
			hasUpper = true
			if i > 0 {
				prev := s[i-1]
				if prev >= 'A' && prev <= 'Z' {
					return s // two uppercase letters in a row -> invalid
				}
			}
		}
	}

	// if no uppercase letters found, it's not camelCase (all-lowercase) -> return unchanged
	if !hasUpper {
		return s
	}

	// 3. It's valid camelCase -> convert to snake_case
	result := ""
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			// add underscore before uppercase unless it's the first character
			if i != 0 {
				result += "_"
			}
			// convert uppercase to lowercase by adding 32 (ASCII)
			result += string(c + 32)
		} else {
			// already lowercase letter -> append as-is
			result += string(c)
		}
	}

	return result
}

func main() {
	fmt.Println(CamelToSnake("HelloWorld"))
	fmt.Println(CamelToSnake("helloWorld"))
	fmt.Println(CamelToSnake("camelCase"))
	fmt.Println(CamelToSnake("CAMELtoSnackCASE"))
	fmt.Println(CamelToSnake("camelToSnakeCase"))
	fmt.Println(CamelToSnake("hey2"))
}
