package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	modelsAPI "groupie-tracker/internal/api/models"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	client  *http.Client
}

const (
	artistsEndpoint   = "/artists"
	locationsEndpoint = "/locations"
	datesEndpoint     = "/dates"
	relationEndpoint  = "/relation"
)

func NewClient() *Client {
	return &Client{
		baseURL: "https://groupietrackers.herokuapp.com/api",
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) fetchJSON(endpoint string, target interface{}) error {
	url := c.baseURL + endpoint
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Get request to the url
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	// Take response from this url
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Check the Status code
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API returned status: %d", resp.StatusCode)
	}

	// Parse JSON to the struct
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return err
	}

	return nil
}

// Methods use constants
func (c *Client) GetArtists() ([]modelsAPI.Artist, error) {
	var artists []modelsAPI.Artist

	err := c.fetchJSON(artistsEndpoint, &artists)
	if err != nil {
		return nil, err
	}

	return artists, nil
}

func (c *Client) GetArtistsByID(id int) (*modelsAPI.Artist, error) {
	artists, err := c.GetArtists()
	if err != nil {
		return nil, err
	}

	for _, artist := range artists {
		if artist.Id == id {
			return &artist, nil
		}
	}

	return nil, errors.New("artist by this id no defined")
}

func (c *Client) GetLocationsByID(id int) (*modelsAPI.Location, error) {
	var location modelsAPI.Location
	endpoint := fmt.Sprintf("%s/%d", locationsEndpoint, id)

	err := c.fetchJSON(endpoint, &location)
	if err != nil {
		return nil, err
	}

	return &location, err
}

func (c *Client) GetDatesByID(id int) (*modelsAPI.Date, error) {
	var dates modelsAPI.Date
	endpoint := fmt.Sprintf("%s/%d", datesEndpoint, id)

	err := c.fetchJSON(endpoint, &dates)
	if err != nil {
		return nil, err
	}

	return &dates, err
}

func (c *Client) GetRelationByID(id int) (*modelsAPI.Relation, error) {
	var relation modelsAPI.Relation
	endpoint := fmt.Sprintf("%s/%d", relationEndpoint, id)

	err := c.fetchJSON(endpoint, &relation)
	if err != nil {
		return nil, err
	}

	return &relation, err
}
