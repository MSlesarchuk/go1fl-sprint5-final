// Package actioninfo выводит общую информацию обо всех тренировках и прогулках.
package actioninfo

import (
	"fmt"
	"log"
)

// DataParser содержит сигнатуры методов Parse() и ActionInfo().
type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

// Info обрабатывает данные об активности и выводит информацию о ней.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Println(err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}
		fmt.Println(info)
	}
}
