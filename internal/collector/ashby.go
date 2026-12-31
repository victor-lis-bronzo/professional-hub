package collector

import (
	"context"
	"io"
	"net/url"
)

const hostAshby = "api.ashbyhq.com"

type ashbyJob struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"jobUrl"`
	Text        string `json:"descriptionPlain"`
	Contract    string `json:"employmentType"`
	Location    string `json:"location"`
	WorkMode    string `json:"workplaceType"`
	PublishedAt string `json:"publishedAt"`
	Listed      *bool  `json:"isListed"`
	Secondary   []struct {
		Location string `json:"location"`
	} `json:"secondaryLocations"`
	Address struct {
		Postal struct {
			Country string `json:"addressCountry"`
		} `json:"postalAddress"`
	} `json:"address"`
	ShowSalary   bool `json:"shouldDisplayCompensationOnJobPostings"`
	Compensation struct {
		Salary string `json:"scrapeableCompensationSalarySummary"`
	} `json:"compensation"`
}

// fetchAshby: a API devolve tudo em uma resposta, sem informar o total. A resposta inteira,
// com o JSON fechado, é a prova de que a lista acabou.
// https://developers.ashbyhq.com/docs/public-job-posting-api
func fetchAshby(ctx context.Context, c *Client, s Source) (Reading, error) {
	u := &url.URL{Scheme: "https", Host: hostAshby, Path: "/posting-api/job-board/" + s.Identifier, RawQuery: "includeCompensation=true"}
	var out []Posting
	err := c.get(ctx, u, func(r io.Reader) error {
		return decodeJobs(r, func(j ashbyJob) {
			if j.Listed != nil && !*j.Listed {
				return // a empresa só a mostra a quem tem o link
			}
			places := []string{j.Location}
			for _, l := range j.Secondary {
				places = append(places, l.Location)
			}
			p := Posting{ID: j.ID, Title: j.Title, URL: j.URL, Text: j.Text, Contract: j.Contract, WorkMode: j.WorkMode,
				PublishedAt: j.PublishedAt, Locations: nonEmpty(places...), Country: j.Address.Postal.Country}
			if j.ShowSalary {
				p.Salary = j.Compensation.Salary
			}
			out = append(out, p)
		}, nil)
	})
	if err != nil {
		return Reading{}, err
	}
	return Reading{Postings: out, Complete: true}, nil
}
