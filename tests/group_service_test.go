package service_test

import (
	"errors"
	modelsAPI "groupie-tracker/internal/api/models"
	"groupie-tracker/internal/models"
	"groupie-tracker/internal/service"
	"reflect"
	"testing"
)

const (
	getArtistsCallCount = 9
	otherRowCallCount   = 3
)

type mockClient struct {
	Data []artist

	calls struct {
		getArtistsByID   int
		getLocationsByID int
		getDatesByID     int
		getRelationByID  int

		idsArtistsByID   []int
		idsLocationsByID []int
		idsDatesByID     []int
		idsRelationByID  []int
	}
}

type artist struct {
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

func (m *mockClient) GetArtists() ([]modelsAPI.Artist, error) {
	var artists []modelsAPI.Artist

	for _, d := range m.Data {
		var artist modelsAPI.Artist

		artist.Id = d.Id
		artist.Name = d.Name
		artist.Members = d.Members
		artist.Image = d.ImageURL
		artist.FirstAlbum = d.FirstAlbum

		artists = append(artists, artist)
	}

	return artists, nil
}

func (m *mockClient) GetArtistsByID(id int) (*modelsAPI.Artist, error) {
	m.calls.getArtistsByID++
	m.calls.idsArtistsByID = append(m.calls.idsArtistsByID, id)

	var artist modelsAPI.Artist

	for _, d := range m.Data {
		if d.Id == id {
			artist.Id = id
			artist.Name = d.Name
			artist.Members = d.Members
			artist.CreationDate = d.CreationYear
			artist.FirstAlbum = d.FirstAlbum
			artist.Image = d.ImageURL
		}
	}

	if artist.Id == 0 {
		return nil, errors.New("Artist by this id not found")
	}

	return &artist, nil
}

func (m *mockClient) GetLocationsByID(id int) (*modelsAPI.Location, error) {
	m.calls.getLocationsByID++
	m.calls.idsLocationsByID = append(m.calls.idsLocationsByID, id)

	var location modelsAPI.Location

	for _, d := range m.Data {
		if d.Id == id {
			location.Id = id
			location.Locations = d.Locations
		}
	}

	if location.Id == 0 {
		return nil, errors.New("Artist by this id not found")
	}

	return &location, nil
}

func (m *mockClient) GetDatesByID(id int) (*modelsAPI.Date, error) {
	m.calls.getDatesByID++
	m.calls.idsDatesByID = append(m.calls.idsDatesByID, id)

	var date modelsAPI.Date

	for _, d := range m.Data {
		if d.Id == id {
			date.Id = id
			date.Dates = d.ConcertDates
		}
	}

	if date.Id == 0 {
		return nil, errors.New("Artist by this id not found")
	}

	return &date, nil
}

func (m *mockClient) GetRelationByID(id int) (*modelsAPI.Relation, error) {
	m.calls.getRelationByID++
	m.calls.idsRelationByID = append(m.calls.idsRelationByID, id)

	var relation modelsAPI.Relation

	for _, d := range m.Data {
		if d.Id == id {
			relation.Id = id
			relation.DatesLocations = d.Relations
		}
	}

	if relation.Id == 0 {
		return nil, errors.New("Artist by this id not found")
	}

	return &relation, nil
}

func TestGetByIdGroup(t *testing.T) {
	tests := []struct {
		name    string
		id      int
		want    *models.Group
		errWant bool

		wantArtistsCall   int
		wantLocationsCall int
		wantDatesCall     int
		wantRelationCall  int
	}{
		{
			name: "1_ImagionDragons",
			id:   1,
			want: &models.Group{
				Id:           1,
				Name:         "Imagine Dragons",
				Members:      []string{"a", "b", "c", "d"},
				ImageURL:     "Photo.png",
				Locations:    []string{"a", "b", "c", "d"},
				ConcertDates: []string{"10-10-10", "10-10-11"},
				FirstAlbum:   "10-10-10",
				CreationYear: 1999,
				Relations:    map[string][]string{"10-10-10": {"test"}},
			},
			errWant: false,

			wantArtistsCall:   1,
			wantLocationsCall: 1,
			wantDatesCall:     1,
			wantRelationCall:  1,
		},
		{
			name:    "2_Eminem",
			id:      22,
			want:    nil,
			errWant: true,

			wantArtistsCall:   1,
			wantDatesCall:     0,
			wantLocationsCall: 0,
			wantRelationCall:  0,
		},
		{
			name: "3_Queen",
			id:   3,
			want: &models.Group{
				Id:   3,
				Name: "Queen",
				Members: []string{
					"Freddie Mercury",
					"Brian May",
					"John Deacon",
					"Roger Meddows-Taylor",
					"Mike Grose",
					"Barry Mitchell",
					"Doug Fogie",
				},
				ImageURL:     "queen.png", // Added for consistency
				Locations:    []string{"a", "b"},
				ConcertDates: []string{"10-10-10", "10-10-11"},
				FirstAlbum:   "10-10-10",
				CreationYear: 1999,
				Relations:    map[string][]string{"10-10-10": {"test"}},
			},
			errWant: false,

			wantArtistsCall:   1,
			wantDatesCall:     1,
			wantLocationsCall: 1,
			wantRelationCall:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockClient{
				Data: []artist{
					{
						Id:           1,
						Name:         "Imagine Dragons",
						Members:      []string{"a", "b", "c", "d"},
						ImageURL:     "Photo.png",
						Locations:    []string{"a", "b", "c", "d"},
						ConcertDates: []string{"10-10-10", "10-10-11"},
						FirstAlbum:   "10-10-10",
						CreationYear: 1999,
						Relations:    map[string][]string{"10-10-10": {"test"}}, // Fixed map value
					}, // Added missing closing brace here
					{
						Id:           2,
						Name:         "Eminem",
						Members:      []string{"Eminem"},
						ImageURL:     "eminem.png", // Added for consistency
						Locations:    []string{"a", "b"},
						ConcertDates: []string{"10-10-10", "10-10-11"},
						FirstAlbum:   "10-10-10",
						CreationYear: 1999,
						Relations:    map[string][]string{"10-10-10": {"test"}},
					},
					{
						Id:   3,
						Name: "Queen",
						Members: []string{
							"Freddie Mercury",
							"Brian May",
							"John Deacon",
							"Roger Meddows-Taylor",
							"Mike Grose",
							"Barry Mitchell",
							"Doug Fogie",
						},
						ImageURL:     "queen.png", // Added for consistency
						Locations:    []string{"a", "b"},
						ConcertDates: []string{"10-10-10", "10-10-11"},
						FirstAlbum:   "10-10-10",
						CreationYear: 1999,
						Relations:    map[string][]string{"10-10-10": {"test"}},
					},
				},
			}

			service := service.NewGroupService(repo)

			got, err := service.GetByIdGroup(tt.id)
			if err != nil {
				if tt.errWant {
					t.Log("Expected Error:", err)
					return
				} else {
					t.Fatal(err)
				}
			}

			if repo.calls.getArtistsByID != tt.wantArtistsCall {
				t.Errorf("Expected GetArtistsById called 1 time, got %d", repo.calls.getArtistsByID)
			}
			if repo.calls.getDatesByID != tt.wantDatesCall {
				t.Errorf("Expected GetDatesByid called 1 time, got %d", repo.calls.getDatesByID)
			}
			if repo.calls.getLocationsByID != tt.wantLocationsCall {
				t.Errorf("Expected GetLocationsById called 1 time got %d", repo.calls.getLocationsByID)
			}
			if repo.calls.getRelationByID != tt.wantRelationCall {
				t.Errorf("Expected GetRelationById called 1 time, got %d", repo.calls.getRelationByID)
			}

			if repo.calls.idsArtistsByID[0] != tt.id {
				t.Errorf("expected GetArtistsByID called with id=%d, got %d", tt.id, repo.calls.idsArtistsByID)
			}
			if repo.calls.idsDatesByID[0] != tt.id {
				t.Errorf("expected GetDatesByID called with id=%d, got %d", tt.id, repo.calls.idsDatesByID)
			}
			if repo.calls.idsRelationByID[0] != tt.id {
				t.Errorf("expected GetRelationByID called with id=%d, got %d", tt.id, repo.calls.idsRelationByID)
			}
			if repo.calls.idsLocationsByID[0] != tt.id {
				t.Errorf("expected GetLocationsByID called with id=%d, got %d", tt.id, repo.calls.idsLocationsByID)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}