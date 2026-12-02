package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

type code struct {
	barcode int
	count   int
}

type topThreeCodes struct {
	first  code
	second code
	third  code
}

func (ttc *topThreeCodes) checkAndAdd(barcodeStr string, count int) {
	barcode, err := strconv.Atoi(barcodeStr)
	if err != nil {
		log.Println(err)
	}

	if ttc.first.count < count {

		ttc.third.barcode = ttc.second.barcode
		ttc.third.count = ttc.second.count

		ttc.second.count = ttc.first.count
		ttc.second.barcode = ttc.first.barcode

		ttc.first.barcode = barcode
		ttc.first.count = count

		return
	}
	if ttc.second.count < count {
		ttc.third.barcode = ttc.second.barcode
		ttc.third.count = ttc.second.count

		ttc.second.barcode = barcode
		ttc.second.count = count
		return
	}
	if ttc.third.count < count {
		ttc.third.barcode = barcode
		ttc.third.count = count
		return
	}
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

	var topThree topThreeCodes
	valMap := make(map[string]int)

	scanner := bufio.NewScanner(file)
	if err := scanner.Err(); err != nil {
		log.Println(`err`)
	}
	for scanner.Scan() {
		line := scanner.Text()
		if val, exists := valMap[line]; exists {
			valMap[line] = val + 1
			topThree.checkAndAdd(line, val+1)

		} else {
			valMap[line] = 1
			topThree.checkAndAdd(line, 1)
		}
	}

	fmt.Println(topThree.first.barcode * topThree.second.barcode * topThree.third.barcode)
}
