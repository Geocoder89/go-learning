
package fileops
import (
	"fmt"
	"os"
	"errors"
	"strconv"
)

func WriteBalanceToFile(value float64, fileName string) {
	valueText :=fmt.Sprint(value)
	os.WriteFile(fileName, []byte(valueText),0644)
}

func ReadBalanceFromFile(filename string) (float64, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return 1000, errors.New(`Failed to find file`)
	}
	valueText := string(data)

	value, err := strconv.ParseFloat(valueText,64)

	if err != nil {
		return 1000,errors.New("Failed to parse stored value")
	}

	return value, nil
}