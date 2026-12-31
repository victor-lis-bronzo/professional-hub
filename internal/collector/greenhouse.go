package collector

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/url"
	"strconv"
)

const hostGreenhouse = "boards-api.greenhouse.io"

type greenhouseJob struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"absolute_url"`
	Content  string `json:"content"`
	Location struct {
		Name string `json:"name"`
	} `json:"location"`
	FirstPublished string `json:"first_published"`
}

// fetchGreenhouse: a API devolve tudo em uma resposta e informa o total.
// https://docs.greenhouse.io/job-board.html
func fetchGreenhouse(ctx context.Context, c *Client, s Source) (Reading, error) {
	u := &url.URL{Scheme: "https", Host: hostGreenhouse, Path: "/v1/boards/" + s.Identifier + "/jobs", RawQuery: "content=true"}
	var out []Posting
	var meta struct {
		Total *int `json:"total"`
	}
	err := c.get(ctx, u, func(r io.Reader) error {
		return decodeJobs(r, func(j greenhouseJob) {
			p := Posting{Title: j.Title, URL: j.URL, PublishedAt: j.FirstPublished,
				// o HTML do anúncio vem escapado dentro do JSON
				Text: plainText(html.UnescapeString(j.Content)), Locations: nonEmpty(j.Location.Name)}
			if j.ID != 0 {
				p.ID = strconv.FormatInt(j.ID, 10)
			}
			out = append(out, p)
		}, map[string]any{"meta": &meta})
	})
	if err != nil {
		return Reading{}, err
	}
	switch {
	case meta.Total == nil:
		return Reading{Postings: out, Reason: "a resposta não informa o total de vagas"}, nil
	case *meta.Total > len(out):
		return Reading{Postings: out, Announced: *meta.Total, Reason: "vieram menos vagas que o total informado"}, nil
	case *meta.Total < len(out):
		return Reading{}, fmt.Errorf("%w: vieram mais vagas que o total informado", ErrIncomplete)
	}
	return Reading{Postings: out, Complete: true, Announced: *meta.Total}, nil
}
