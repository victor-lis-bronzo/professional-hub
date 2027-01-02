package emailalerts

import (
	"strings"
	"testing"
)

// common.js já corta antes; CheckJobs também vale sozinho, para quem recebe vagas do Google.
func TestConferirVagas(t *testing.T) {
	ok := Job{Title: "Dev", Company: "Empresa Aurora", URL: "https://example.com/1"}
	with := func(f func(*Job)) []Job {
		j := ok
		f(&j)
		return []Job{ok, j}
	}
	many := make([]Job, MaxJobs+1)
	for i := range many {
		many[i] = ok
	}
	if why := CheckJobs(many[:MaxJobs]); why != "" {
		t.Errorf("50 vagas: %s", why)
	}
	for name, c := range map[string]struct {
		jobs []Job
		want string
	}{
		"nenhuma":      {nil, "nenhuma vaga encontrada"},
		"51":           {many, "mais de 50 vagas"},
		"sem título":   {with(func(j *Job) { j.Title = "" }), "a vaga 2 veio sem título"},
		"sem empresa":  {with(func(j *Job) { j.Company = "" }), "a vaga 2 veio sem empresa"},
		"sem link":     {with(func(j *Job) { j.URL = "" }), "a vaga 2 veio sem link"},
		"data:":        {with(func(j *Job) { j.URL = "data:text/html,x" }), "não é um endereço"},
		"sem servidor": {with(func(j *Job) { j.URL = "https:///x" }), "não é um endereço"},
		"link longo":   {with(func(j *Job) { j.URL = "https://example.com/" + strings.Repeat("a", MaxURL) }), "passou de 2000"},
		"campo longo":  {with(func(j *Job) { j.Salary = strings.Repeat("a", MaxField+1) }), "mais de 300"},
	} {
		if why := CheckJobs(c.jobs); !strings.Contains(why, c.want) {
			t.Errorf("%s: %q; quer %q", name, why, c.want)
		}
	}
}
