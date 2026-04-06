package modelsAPI

type Location struct {
	Id        int      `json:"id"`
	Locations []string `json:"locations"`

	// Link
	DatesURL string `json:"dates"`
}