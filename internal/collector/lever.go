package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	hostLever   = "api.lever.co"
	hostLeverEU = "api.eu.lever.co"

	leverPage     = 100
	leverMaxPages = 50
)

type leverJob struct {
	ID         string `json:"id"`
	Title      string `json:"text"`
	URL        string `json:"hostedUrl"`
	Country    string `json:"country"`
	CreatedAt  int64  `json:"createdAt"` // milissegundos
	WorkMode   string `json:"workplaceType"`
	Text       string `json:"descriptionPlain"`
	Additional string `json:"additionalPlain"`
	Categories struct {
		Commitment string   `json:"commitment"`
		Location   string   `json:"location"`
		All        []string `json:"allLocations"`
	} `json:"categories"`
	Lists []struct {
		Title   string `json:"text"`
		Content string `json:"content"`
	} `json:"lists"`
	SalaryRange *struct {
		Min      *json.Number `json:"min"`
		Max      *json.Number `json:"max"`
		Currency string       `json:"currency"`
		Interval string       `json:"interval"`
	} `json:"salaryRange"`
}

func (j leverJob) posting() Posting {
	p := Posting{ID: j.ID, Title: j.Title, URL: j.URL, Country: j.Country, Contract: j.Categories.Commitment,
		Locations: nonEmpty(append([]string{j.Categories.Location}, j.Categories.All...)...)}
	if j.WorkMode != "unspecified" {
		p.WorkMode = j.WorkMode
	}
	if j.CreatedAt > 0 {
		p.CreatedAt = time.UnixMilli(j.CreatedAt).UTC().Format(time.RFC3339)
	}
	parts := []string{j.Text}
	for _, l := range j.Lists {
		parts = append(parts, l.Title+"\n"+plainText(l.Content))
	}
	p.Text = strings.Join(nonEmpty(append(parts, j.Additional)...), "\n\n")
	if s := j.SalaryRange; s != nil && s.Min != nil && s.Max != nil && s.Currency != "" {
		p.Salary = strings.TrimSpace(fmt.Sprintf("%s %s-%s %s", s.Currency, *s.Min, *s.Max, s.Interval))
	}
	return p
}

// fetchLever lê página por página. Cada página nova começa na última vaga já lida: se
// outra vaga estiver nesse lugar, a lista mudou no meio da leitura e uma vaga pode ter
// sido pulada. Acabou quando só essa vaga volta; o tamanho da página não prova nada,
// porque a plataforma pode limitá-lo por conta própria. Se a lista mudar ou não acabar, o
// que foi lido vale, como leitura incompleta.
// https://github.com/lever/postings-api
func fetchLever(ctx context.Context, c *Client, s Source) (Reading, error) {
	host := hostLever
	if s.EU {
		host = hostLeverEU
	}
	var out []Posting
	seen := map[string]bool{}
	for range leverMaxPages {
		skip, last := 0, ""
		if len(out) > 0 {
			skip, last = len(out)-1, out[len(out)-1].ID
		}
		q := url.Values{"mode": {"json"}, "limit": {strconv.Itoa(leverPage)}, "skip": {strconv.Itoa(skip)}}
		u := &url.URL{Scheme: "https", Host: host, Path: "/v0/postings/" + s.Identifier, RawQuery: q.Encode()}
		before, got, changed := len(out), 0, false
		err := c.get(ctx, u, func(r io.Reader) error {
			return decodeList(json.NewDecoder(r), func(j leverJob) {
				got++
				if before > 0 && got == 1 {
					if j.ID == last {
						return // a vaga que já fechava a página anterior
					}
					changed = true
				}
				if seen[j.ID] {
					changed = true
					return
				}
				seen[j.ID] = true
				out = append(out, j.posting())
			})
		})
		if err != nil {
			return Reading{}, err
		}
		if changed || (before > 0 && got == 0) {
			return Reading{Postings: out, Reason: "a lista mudou durante a leitura"}, nil
		}
		if len(out) == before {
			return Reading{Postings: out, Complete: true}, nil
		}
	}
	return Reading{Postings: out, Reason: "páginas demais"}, nil
}
