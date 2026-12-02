package day2

import (
	"fmt"
	"os"
)

const colors = "roygbv"

func Ejercicio_dia_2() {

	bytes, err := os.ReadFile("./day2/input2.txt")
	if err != nil {
		fmt.Println("error en el reading the fioe", err)
	}

	const colors = "roygbv"

	mapita := colorsMapInit(colors)
	accumulateJump := 0

	currByte := colors[0]

	for i := 0; i < len(bytes); i++ {
		targetByte := bytes[i]
		fmt.Println("current: ", string(currByte), " target: ", string(targetByte))
		jump := calculate_jump(len(colors), rune(currByte), rune(targetByte), mapita)
		fmt.Println("salto: ", jump)
		accumulateJump += jump
		currByte = targetByte
	}

	fmt.Println("final jump es: ", accumulateJump)
}

func calculate_jump(length int, current, target rune, mapita map[rune]int) int {

	curr_index, exists := mapita[current]
	if !exists {
		fmt.Println("NO EXISTE ERROR, rune: ", current)
		return -1
	}

	target_index, exists := mapita[target]
	if !exists {
		fmt.Println("NO EXISTE ERROR, rune: ", current)
		return -1
	}

	if target_index == curr_index {
		return length
	} else if target_index > curr_index {
		return target_index - curr_index
	} else {
		return length + target_index - curr_index
	}
}

func colorsMapInit(colors string) map[rune]int {
	mapita := make(map[rune]int)

	for i, v := range colors {
		mapita[v] = i
	}
	return mapita
}

func Second_part() {

	//crear un mapa para obtener cuantas hay de cada una
	bytes, err := os.ReadFile("./day2/input2.txt")
	if err != nil {
		fmt.Println("error en el reading the fioe", err)
	}

	colorsMap := colorsMapInit(colors)
	countMap := make(map[rune]int, len(bytes))
	reoderedArr := []rune{}

	for _, v := range bytes {
		countMap[rune(v)]++
	}

	count, _ := countMap['r']

	for range count {
		reoderedArr = append(reoderedArr, 'r')
	}
	delete(countMap, 'r')

	//leer en el mapa. Calcular cual seria la que mas se acerca usando
	// 1. Si existe la misma letra (solo ocurre en el caso de la R) tomar ese valor.
	// 2.

	currLetter := 'r'
	lengthCountMap := len(countMap)

	for i := 0; i < lengthCountMap; i++ {
		letter := next_letter(currLetter, colorsMap, countMap)

		if letter == '0' {
			break
		}
		//apendeamos en el array
		letterCount, _ := countMap[letter]
		for range letterCount {
			reoderedArr = append(reoderedArr, letter)
		}
		delete(countMap, letter)
		currLetter = letter
	}

	fmt.Println("final: ", string(reoderedArr[:]))

	if len(reoderedArr) != len(bytes) {
		fmt.Println("el length de ambos es disitnto reorder: ", len(reoderedArr), " normal: ", len(bytes))
	}

}

func next_letter(currLetter rune, colorsMap, countMap map[rune]int) rune {
	currLetterIndex, exists := colorsMap[currLetter]
	if !exists {
		panic("paniccc")
	}

	for i := 1; i < len(colors)-1; i++ {
		posibleLetter := calculate_furthest_letter(currLetterIndex, len(colors), i)

		_, exists := countMap[posibleLetter]

		if exists {
			return posibleLetter
		}

	}

	return '0'
}

func calculate_furthest_letter(currLetterIndex int, length int, minus int) rune {
	val := currLetterIndex - minus

	if val >= 0 {
		return rune(colors[val])
	}
	return rune(colors[length+currLetterIndex-minus])
}
