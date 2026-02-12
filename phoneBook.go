package main

import (
	"fmt"
	"math/rand"
	"os"
	"path"
	"strconv"
)

type Entry struct {
	Name    string
	Surname string
	Tel     string
}

var data = []Entry{}
var Min = 65
var Max = 91

func random(min, max int) int {
	return rand.Intn(max-min) + min
}

func getString(len int) string {
	temp := ""
	startChar := "!"
	i := 1
	for {
		randNum := random(Min, Max)
		newChar := string(startChar[0] + byte(randNum))
		temp = temp + newChar
		if i == len {
			break
		}

		i++
	}
	return temp
}

func search(key string) *Entry {
	for i, v := range data {
		if v.Tel == key {
			return &data[i]
		}
	}
	fmt.Println("user not found")
	return nil
}

func populate(n int) {
	for i := 0; i < n; i++ {
		Name := getString(5)
		Surname := getString(8)
		Tel := strconv.Itoa(random(1000, 6666))
		data = append(data, Entry{Name, Surname, Tel})
	}
}

func list() {
	for _, v := range data {
		fmt.Println(v)
	}
}

func main() {
	n := 100
	populate(n)
	fmt.Printf("Generated %d values in data!", n)

	arguments := os.Args
	if len(arguments) == 1 {
		exe := path.Base(arguments[0])
		fmt.Printf("Usage: %s search | list <arguments>", exe)
		return
	}

	switch arguments[1] {
	case "search":
		if len(arguments) < 3 {
			fmt.Println("Usage: search Surname")
			return
		}
		person := search(arguments[2])
		if person == nil {
			fmt.Println("Person not found")
		} else {
			fmt.Println(*person)
		}
	case "list":
		list()
	case "default":
		fmt.Println("not a valid option")
	}
}
