package service

import (
	"errors"
	modelsAPI "groupie-tracker/internal/api/models"
	"groupie-tracker/internal/models"
	"log"
	"strings"
	"sync"
	"time"
)

type APIProvider interface {
	GetArtists() ([]modelsAPI.Artist, error)
	GetArtistsByID(id int) (*modelsAPI.Artist, error)
	GetLocationsByID(id int) (*modelsAPI.Location, error)
	GetDatesByID(id int) (*modelsAPI.Date, error)
	GetRelationByID(id int) (*modelsAPI.Relation, error)
}

type GroupService struct {
	Mu       sync.RWMutex
	provider APIProvider
	Cache    map[int]models.Group
	CacheAll []models.Group
}

func NewGroupService(provider APIProvider) *GroupService {
	return &GroupService{
		provider: provider,
		Cache:    make(map[int]models.Group),
		CacheAll: []models.Group{},
	}
}

// GetFullGroups - загружает данные один раз, кеширует весь список и map по id.
// GetByIdGroup - сначала смотрит в map-кэш, и только если данных нет — инициирует загрузку и кеширование.

func (g *GroupService) GetFullGroups() ([]models.Group, error) {
	start := time.Now()
	defer func() {
		log.Printf("GetFullGroups took: %v", time.Since(start))
	}()

	g.Mu.RLock()
	if len(g.CacheAll) != 0 {
		groups := make([]models.Group, len(g.CacheAll))
		copy(groups, g.CacheAll)
		g.Mu.RUnlock()

		return groups, nil
	}
	g.Mu.RUnlock()

	artists, err := g.provider.GetArtists()
	if err != nil {
		log.Println("Get Artist Error", err)
		return nil, err
	}

	groups, err := FetchGroupDetails(artists, g.provider)
	if err != nil {
		log.Println("Group Fetch Details", err)
		return nil, err
	}

	g.Mu.Lock()
	defer g.Mu.Unlock()

	g.CacheAll = groups

	for _, group := range groups {
		g.Cache[group.Id] = group
	}

	return groups, nil
}

func (g *GroupService) GetByIdGroup(id int) (*models.Group, error) {
	log.Printf("Cache(GetByIdGroup): %v\n", g.Cache)

	g.Mu.RLock()
	if v, ok := g.Cache[id]; ok {
		g.Mu.RUnlock()
		value := v
		return &value, nil
	}
	g.Mu.RUnlock()

	artist, err := g.provider.GetArtistsByID(id)
	if err != nil {
		return nil, err
	}

	location, err := g.provider.GetLocationsByID(artist.Id)
	if err != nil {
		return nil, err
	}

	date, err := g.provider.GetDatesByID(artist.Id)
	if err != nil {
		return nil, err
	}

	relation, err := g.provider.GetRelationByID(artist.Id)
	if err != nil {
		return nil, err
	}

	group := models.Group{
		Id:           artist.Id,
		Name:         artist.Name,
		Members:      artist.Members,
		ImageURL:     artist.Image,
		CreationYear: artist.CreationDate,
		FirstAlbum:   artist.FirstAlbum,
		Locations:    location.Locations,
		Relations:    relation.DatesLocations,
		ConcertDates: date.Dates,
	}

	g.Mu.Lock()
	defer g.Mu.Unlock()
	g.Cache[artist.Id] = group

	return &group, nil
}

func (g *GroupService) GetByFilter(filter *models.Filter) ([]models.Group, error) {
	var (
		groups        []models.Group
		queryName     = strings.ToLower(strings.TrimSpace(filter.Name))
		nameNotNil    = strings.TrimSpace(queryName) != ""
		maxNotNull    = filter.MaxYear != 0
		minNotNull    = filter.MinYear != 0
		membersNotNil = filter.MemberNumbers != ""
	)

	if minNotNull && maxNotNull && (filter.MinYear > filter.MaxYear) {
		return nil, errors.New("Invalid Date")
	}

	if nameNotNil {
		for _, team := range g.CacheAll {
			if strings.HasPrefix(strings.ToLower(team.Name), queryName) {
				log.Println("QueryName:", queryName)
				groups = append(groups, team)
			}
		}
	} else {
		groups = g.CacheAll
	}

	var newGroups []models.Group

	if !minNotNull && !maxNotNull {
		newGroups = groups
	} else {
		for _, team := range groups {
			if minNotNull && maxNotNull && (team.CreationYear >= filter.MinYear && team.CreationYear <= filter.MaxYear) {
				newGroups = append(newGroups, team)
			} else if minNotNull && !maxNotNull && (team.CreationYear >= filter.MinYear) {
				newGroups = append(newGroups, team)
			} else if maxNotNull && !minNotNull && (team.CreationYear <= filter.MaxYear) {
				newGroups = append(newGroups, team)
			}
		}
	}
	var nGroups []models.Group

	if !membersNotNil {
		return newGroups, nil
	}

	var memberNumbers []rune

	for _, char := range filter.MemberNumbers {
		if char != ' ' {
			memberNumbers = append(memberNumbers, char)
		}
	}

	for _, team := range newGroups {
		switch string(memberNumbers) {
		case "1":
			if len(team.Members) == 1 {
				nGroups = append(nGroups, team)
			}
		case "2":
			if len(team.Members) == 2 {
				nGroups = append(nGroups, team)
			}
		case "3-5":
			if len(team.Members) >= 3 && len(team.Members) <= 5 {
				nGroups = append(nGroups, team)
			}
		case "6+":
			if len(team.Members) >= 6 {
				nGroups = append(nGroups, team)
			}
		}
	}

	return nGroups, nil
}

func FetchGroupDetails(artists []modelsAPI.Artist, provider APIProvider) ([]models.Group, error) {
	type result struct {
		group models.Group
		err   error
	}

	ch := make(chan result, len(artists))
	sem := make(chan struct{}, 10) // ограничиваем до 10 одновременных запросов
	for _, artist := range artists {
		go func(a modelsAPI.Artist) {
			sem <- struct{}{}        // занять слот
			defer func() { <-sem }() // освободить слот

			// Запускаем 3 запроса параллельно для одного артиста
			locCh := make(chan *modelsAPI.Location)
			dateCh := make(chan *modelsAPI.Date)
			relCh := make(chan *modelsAPI.Relation)
			errCh := make(chan error, 3)

			go func() {
				loc, err := provider.GetLocationsByID(a.Id)
				if err != nil {
					errCh <- err
					locCh <- nil
				} else {
					locCh <- loc
				}
			}()

			go func() {
				date, err := provider.GetDatesByID(a.Id)
				if err != nil {
					errCh <- err
					dateCh <- nil
				} else {
					dateCh <- date
				}
			}()

			go func() {
				rel, err := provider.GetRelationByID(a.Id)
				if err != nil {
					errCh <- err
					relCh <- nil
				} else {
					relCh <- rel
				}
			}()

			// Собираем результаты
			var err error
			select {
			case e := <-errCh:
				err = e
			default:
			}

			location := <-locCh
			date := <-dateCh
			relation := <-relCh

			if err != nil {
				ch <- result{err: err}
				return
			}

			group := models.Group{
				Id:           a.Id,
				Name:         a.Name,
				Members:      a.Members,
				ImageURL:     a.Image,
				CreationYear: a.CreationDate,
				FirstAlbum:   a.FirstAlbum,
				Locations:    location.Locations,
				ConcertDates: date.Dates,
				Relations:    relation.DatesLocations,
			}

			ch <- result{group: group}
		}(artist)
	}

	// Собираем все результаты
	groups := make([]models.Group, 0, len(artists))
	for i := 0; i < len(artists); i++ {
		res := <-ch
		if res.err != nil {
			return nil, res.err
		}
		groups = append(groups, res.group)
	}

	return groups, nil
}
