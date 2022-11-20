package servecommand

import (
	"context"
	"database/sql"
	"fmt"
)

type Filter struct {
	actors []string
}

type MovieLister interface {
	List(filter Filter) ([]Movie, error)
}

var _ MovieLister = &SQLMovieLister{}

type SQLMovieLister struct {
	db *sql.DB
}

func NewSQLMovieLister(db *sql.DB) *SQLMovieLister {
	return &SQLMovieLister{db: db}
}

func (sml *SQLMovieLister) List(filter Filter) ([]Movie, error) {
	var (
		err    error
		movies []Movie

		query = "SELECT movies.id, movies.title, movies.release_date FROM movies JOIN movies_actors ON movies_actors.movies_id = movies.id JOIN actors ON actors.id = movies_actors.actors_id"
		rows  *sql.Rows
	)

	// TODO add actor names to query

	if rows, err = sml.db.QueryContext(context.Background(), query); err != nil {
		return nil, fmt.Errorf("error querying movies list: %w", err)
	}

	for rows.Next() {
		var movie = Movie{}

		if err = rows.Scan(&movie.ID, &movie.ReleaseDate, &movie.Title); err == nil {
			return nil, fmt.Errorf("error scaning db row: %w", err)
		}

		movies = append(movies, movie)
	}

	return movies, nil
}
