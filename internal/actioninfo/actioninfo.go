package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает типы, которые умеют разбирать входные данные
// и формировать информацию об активности.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info разбирает строки с данными об активности и выводит информацию о каждой из них.
func Info(dataset []string, dp DataParser) {
	for _, datastring := range dataset {
		if err := dp.Parse(datastring); err != nil {
			log.Printf("ошибка разбора данных %q: %v", datastring, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка формирования информации %q: %v", datastring, err)
			continue
		}

		fmt.Println(info)
	}
}
