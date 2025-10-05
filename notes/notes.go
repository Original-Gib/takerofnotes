package notes

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Note struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (n Note) Save() error {

	fileName := strings.ReplaceAll(n.Title, " ", "_")
	fileName = strings.ToLower(fileName) + ".json"

	json, err := json.Marshal(n)

	if err != nil {
		return errors.New("error writing to json")
	}

	return os.WriteFile(fileName, json, 0644)
}

func New(title string, content string) (Note, error) {

	if title == "" || content == "" {
		return Note{}, errors.New("all values must be input")
	}

	return Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}, nil
}

func (n Note) PrintNote() {
	fmt.Printf("Your note titled %v has the following content: \n\n%v\n\n", n.Title, n.Content)
}
