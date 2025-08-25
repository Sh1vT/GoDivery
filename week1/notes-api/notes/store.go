package notes

//operations for note: CRUD
type Store interface{
	AddNote(note Note) (Note, error)
	ListNotes() ([]Note, error)
	UpdateNote(ID int, note Note) (Note, error)
	DeleteNote(ID int) (Note, error)
}