package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/takerofnotes/notes"
)

func main() {
	title, content := getNoteData()

	note, err := notes.New(title, content)

	if err != nil {
		fmt.Println(err)
		return
	}

	note.PrintNote()

	err = note.Save()

	if err != nil {
		fmt.Println("Saving Note Failed")
		return
	}

	fmt.Println("Saving note succeeded!")

}

func getNoteData() (string, string) {
	title := getUserInput("Enter title: ")

	content := getUserInput("Note content: ")

	return title, content
}

func getUserInput(prompt string) string {
	fmt.Print(prompt)

	reader := bufio.NewReader(os.Stdin)

	value, err := reader.ReadString('\n')

	if err != nil {
		return ""
	}

	value = strings.TrimSuffix(value, "\n")
	value = strings.TrimSuffix(value, "\r")

	return value
}
