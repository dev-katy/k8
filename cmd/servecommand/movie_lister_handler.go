package servecommand

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

var _ http.Handler = &MovieListerHandler{}

type MovieListerHandler struct {
	Lister MovieLister
}

func (mlh *MovieListerHandler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	var (
		err    error
		movies []Movie

		filter Filter
	)

	filter, err = buildFilters(req.URL.Query())

	if movies, err = mlh.Lister.List(filter); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("{\"error:\":\"%s\"}", err.Error())))
	}

	_ = json.NewEncoder(w).Encode(movies)
	w.WriteHeader(http.StatusOK)
}

func buildFilters(queryValues url.Values) (Filter, error) {
	return Filter{
		actors: queryValues["actors"],
	}, nil
}
