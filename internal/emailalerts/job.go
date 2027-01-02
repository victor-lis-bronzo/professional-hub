package emailalerts

import (
	"fmt"
	"net/url"
	"unicode/utf8"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Limites de uma leitura (wiki/concepts/alertas-por-email.md, "Limites").
const (
	MaxJobs  = 50
	MaxField = 300
	MaxURL   = 2000
)

// Job é uma vaga como o código do Google a entrega. O que o e-mail não diz fica vazio.
type Job struct {
	Title       string `json:"title"`
	Company     string `json:"company"`
	URL         string `json:"url"`
	Location    string `json:"location"`
	WorkMode    string `json:"work_mode"`
	Contract    string `json:"contract"`
	Salary      string `json:"salary"`
	PublishedAt string `json:"published_at"`
}

// CheckJobs diz o que impede as vagas de um e-mail de entrar; vazio, nada. Uma vaga ruim derruba
// o e-mail inteiro: nada entra pela metade.
func CheckJobs(jobs []Job) string {
	if len(jobs) == 0 {
		return "nenhuma vaga encontrada"
	}
	if len(jobs) > MaxJobs {
		return fmt.Sprintf("o e-mail trouxe mais de %d vagas", MaxJobs)
	}
	for i, j := range jobs {
		n := i + 1
		switch {
		case norm.IsEmpty(j.Title):
			return fmt.Sprintf("a vaga %d veio sem título", n)
		case norm.IsEmpty(j.Company):
			return fmt.Sprintf("a vaga %d veio sem empresa", n)
		case j.URL == "":
			return fmt.Sprintf("a vaga %d veio sem link", n)
		}
		// o hub compara as vagas pelo endereço: o que ele não aceita também não entra
		_, keyErr := norm.URLKey(j.URL)
		if u, err := url.Parse(j.URL); keyErr != nil || err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
			return fmt.Sprintf("o link da vaga %d não é um endereço da internet", n)
		}
		if utf8.RuneCountInString(j.URL) > MaxURL {
			return fmt.Sprintf("o link da vaga %d passou de %d caracteres", n, MaxURL)
		}
		for _, f := range []string{j.Title, j.Company, j.Location, j.WorkMode, j.Contract, j.Salary, j.PublishedAt} {
			if utf8.RuneCountInString(f) > MaxField {
				return fmt.Sprintf("a vaga %d tem um texto com mais de %d caracteres", n, MaxField)
			}
		}
	}
	return ""
}
