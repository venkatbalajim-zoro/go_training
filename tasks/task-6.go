package tasks

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// student data struct
type Student struct {
	FullName   string  `json:"name"`
	Maths      float64 `json:"maths"`
	Literature float64 `json:"literature"`
	Physics    float64 `json:"physics"`
	Average    float64 `json:"average"`
}

// function to list students
func list(data []Student) {
	fmt.Println("\nResults: ")
	for _, elt := range data {
		fmt.Printf(
			"Name: %s\nMaths score: %.1f\nLiterature score: %.1f\nPhysics score: %.1f\nAverage score: %.1f\n\n",
			elt.FullName, elt.Maths, elt.Literature, elt.Physics, elt.Average,
		)
	}
}

// function to add new student
func add(data []Student) []Student {
	var name string
	var maths, literature, physics float64
	var average float64

	fmt.Print("Enter student name: ")
	fmt.Scanln(&name)
	fmt.Print("Enter Maths score: ")
	fmt.Scanln(&maths)
	fmt.Print("Enter Literature score: ")
	fmt.Scanln(&literature)
	fmt.Print("Enter Physics score: ")
	fmt.Scanln(&physics)

	average = ((maths+literature)*2 + physics) / 5.0

	newStudent := Student{
		FullName:   cases.Title(language.English).String(name),
		Maths:      maths,
		Literature: literature,
		Physics:    physics,
		Average:    average,
	}
	data = append(data, newStudent)
	fmt.Println("Student added successfully!")
	return data
}

// function to search for students
func search(data []Student, keyword string) []Student {
	result := make([]Student, 0)
	for _, elt := range data {
		if strings.Contains(strings.ToLower(elt.FullName), keyword) {
			result = append(result, elt)
		}
	}
	return result
}

// function to delete a student
func delete(data []Student, index int) []Student {
	if index < 0 || index >= len(data) {
		fmt.Println("Invalid index position")
		return nil
	} else if len(data) == 0 {
		fmt.Println("Empty list so unable to delete")
		return nil
	}

	if index == 0 {
		return data[1:]
	}

	result := data[:index]
	if index+1 < len(data) {
		result = append(result, data[index+1:]...)
	}
	fmt.Println("Student deleted successfully!")
	return result
}

func StudentsManagement() {
	// open or create JSON file
	file, err := os.OpenFile("students.json", os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		log.Fatalf("Failed to open: %v", err)
	}
	defer file.Close()

	// extract the raw content
	content, err := io.ReadAll(file)
	if err != nil {
		log.Fatalln(err)
	}

	// unmarshal the raw content
	var data []Student
	if len(content) > 0 {
		err = json.Unmarshal(content, &data)
		if err != nil {
			log.Fatalln(err)
		}
	} else {
		data = []Student{}
	}

	// display the menu options
	fmt.Println("\nAvailable options:")
	menu := map[int]string{
		1: "List the students",
		2: "Add new student",
		3: "Search a student",
		4: "Delete a student",
		0: "Exit the program",
	}
	for i := 0; i <= 4; i++ {
		fmt.Printf("%d - %s\n", i, menu[i])
	}

	// perform the operations
	option := -1
	for option != 0 {
		fmt.Print("\nEnter the option: ")
		fmt.Scan(&option)

		switch option {
		case 0:
			file.Seek(0, 0)
			file.Truncate(0)
			encoder := json.NewEncoder(file)
			encoder.SetIndent("", "    ")
			err = encoder.Encode(data)
			if err != nil {
				log.Fatalln("Failed to save data:", err)
			}
			fmt.Println("Data saved successfully.\nExiting the program ...")
			return
		case 1:
			list(data)
		case 2:
			data = add(data)
		case 3:
			var keyword string
			fmt.Print("Enter the keyword: ")
			fmt.Scan(&keyword)
			result := search(data, strings.ToLower(keyword))
			list(result)
		case 4:
			var index int
			fmt.Print("Enter the index number: ")
			fmt.Scan(&index)
			data = delete(data, index)
		default:
			fmt.Println("Invalid option")
		}
	}
}
