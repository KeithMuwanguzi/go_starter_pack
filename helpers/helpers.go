package helpers

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func GetStringShort(fieldName string) string {
	var value string
	fmt.Printf("Enter %s:", fieldName)
	fmt.Scan(&value)
	return value
}

func GetStringsLong(fieldName string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter ", fieldName)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	return input
}

func GetFloat64(fieldName string) float64 {
	for {
		value := GetStringsLong(fieldName)
		number, err := strconv.ParseFloat(value, 64)
		if err != nil {
			fmt.Println("Invalid number, please try again.")
			continue
		}
		return number
	}
}
