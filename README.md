# Groupie Tracker

This web project will use external APIs to fetch data about musical groups.

### APIs

1) Artists: 	"https://groupietrackers.herokuapp.com/api/artists"
2) Locations: 	"https://groupietrackers.herokuapp.com/api/locations"
3) Dates: 	"https://groupietrackers.herokuapp.com/api/dates"
4) Relation: "https://groupietrackers.herokuapp.com/api/relation"

## Project Structure

```
cmd/web/main.go
internal/
 ├── api/
 ├── handlers/
 ├── service/
 ├── middleware/
 ├── models/
 └── server.js
templates
├──artistDetail.html
├──errorPage.html
└──index.html
```

## How to run project ?

go run ./cmd/web

Server will start on http://localhost:1111

## Where are Tests ?

```
Groupie-Tracker
├──...
└──tests
```

Tests in this directory provide coverage for method GetGroupById.

## Screen of the Groupie Tracker

![Screenshot](groupie_screen.png)