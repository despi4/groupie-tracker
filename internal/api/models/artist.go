package modelsAPI

type Artist struct {
	Id           int      `json:"id"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstalbum"`
	Image        string   `json:"image"`

	// Links
	LocationsURL   string `json:"locations"`
	ConcertDateURL string `json:"concertDate"`
	RelationsURL   string `json:"Relations"`
}
