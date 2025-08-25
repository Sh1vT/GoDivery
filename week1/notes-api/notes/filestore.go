package notes

import (
	"encoding/json"
	"fmt"
	"os"
)

type FileStore struct {
	Filename string
	Notes []Note
	NextID int //stores the next index expected for a note
}

func (fs* FileStore) Save () error {
	data, err := json.MarshalIndent(fs.Notes, "", "  ")
	if err!=nil {
		return fmt.Errorf("error parsing to JSON: %w", err)
	}
	err = os.WriteFile(fs.Filename, data, 0644)
	if err!=nil {
		return fmt.Errorf("error writing to file: %w", err)
	}
	return nil
}

func (fs* FileStore) Load () {
	data, err := os.ReadFile(fs.Filename)
	if err!=nil {
		if os.IsNotExist(err) {
			fs.Notes = []Note{}
			return
		}
		fmt.Println("Error reading file ", err)
		return
	}

	err = json.Unmarshal(data, &fs.Notes)
	if err!=nil {
		fmt.Println("Error decoding json ", err)
	}

	//updating maxID
	max := 0
	for i := 0; i < len(fs.Notes); i++ {
		if fs.Notes[i].ID>max {
			max = fs.Notes[i].ID
		}
	}
	fs.NextID = max + 1
}

func (fs* FileStore) AddNote (note Note) (Note, error) {
	note.ID = fs.NextID
	fs.Notes = append(fs.Notes, note)
	err := fs.Save()
	if err!=nil {
		return Note{}, fmt.Errorf("error when saving: %w", err)
	}
	fs.NextID+=1
	return note, nil
}

func (fs* FileStore) ListNotes () []Note {
	return fs.Notes
}

func (fs* FileStore) UpdateNote (ID int, note Note) (Note, error) {
	for i := 0; i < len(fs.Notes); i++ {
		if fs.Notes[i].ID==ID {
			oldID := fs.Notes[i].ID
			fs.Notes[i] = note
			fs.Notes[i].ID = oldID
			return fs.Notes[i], fs.Save()
		}
	}
	return Note{}, fmt.Errorf("error finding note with ID: %d", ID)
}

func (fs* FileStore) DeleteNote (ID int) error {
	for i := 0; i < len(fs.Notes); i++ {
		if fs.Notes[i].ID==ID {
			fs.Notes = append(fs.Notes[:i], fs.Notes[i+1:]...)
			return fs.Save()
		}
	}
	return fmt.Errorf("error finding note with ID: %d", ID)
}