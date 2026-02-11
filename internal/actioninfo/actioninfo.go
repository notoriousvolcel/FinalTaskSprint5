package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает типы, которые парсят строку и возвращают информацию об активности.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обходит строки данных, парсит их черези выводит информацию, логируя ошибки.
func Info(dataset []string, dp DataParser) {

	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println("parse error:", err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("action info error:", err)
			continue
		}

		fmt.Println(info)
	}
}
