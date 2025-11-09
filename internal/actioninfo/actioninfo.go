package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println("parse error: %w", err)
			continue
		}

		str, err := dp.ActionInfo()
		if err != nil {
			log.Println("print error: %w", err)
		}
		fmt.Println(str)
	}
}
