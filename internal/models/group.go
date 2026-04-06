package models

type Group struct {
	Id       int
	Name     string
	Members  []string
	ImageURL string

	Locations    []string
	ConcertDates []string
	FirstAlbum   string
	CreationYear int
	Relations    map[string][]string
}
