package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type code struct {
	code  string
	count int
}

func main() {
	fmt.Println(`starting process`)
	filename := `day_1_puzzle_input.txt`
	file, err := os.Open(filename)
	if err != nil {
		log.Println(`error opening file`)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Println(err)
		}
	}(file)

	valMap := make(map[string]int)

	scanner := bufio.NewScanner(file)
	if err := scanner.Err(); err != nil {
		log.Println(`err`)
	}
	for scanner.Scan() {
		line := scanner.Text()
		if val, exists := valMap[line]; exists {
			valMap[line] = val + 1
		} else {
			valMap[line] = 1
		}
	}
	var topThree []code
	for key, val := range valMap {
		tmpCode := code{code: key, count: val}
		if len(topThree) < 3 {
			topThree = append(topThree, tmpCode)
			continue
		}
		if val > topThree[0].count {
			topThree[0] = tmpCode
			continue
		}
		if val > topThree[1].count {
			topThree[1] = tmpCode
			continue
		}
		if val > topThree[2].count {
			topThree[2] = tmpCode
			continue
		}
	}
	fmt.Println(topThree[0].code, topThree[1].code, topThree[2].code)
}
