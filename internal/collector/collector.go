// Package collector lê as vagas publicadas nas APIs públicas das plataformas aprovadas e,
// no teste de uma página, o JobPosting que ela publica.
// É determinístico: devolve o que a plataforma informou e deixa vazio o que ela não
// informou. Não grava nada; quem guarda é a camada de dados.
package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Plataformas com leitor. Os valores são os mesmos de store.SourcePlatform*.
const (
	Greenhouse = "greenhouse"
	Lever      = "lever"
	Ashby      = "ashby"
)

// Source é uma fonte já reconhecida.
type Source struct {
	Platform   string
	Identifier string
	// EU indica uma conta do Lever na instância europeia, que tem outro endereço.
	EU bool
	// URL é o endereço digitado, usado só pelo leitor de página (plataforma "pagina").
	URL string
}

// NewSource monta a fonte guardada no hub. Nas plataformas, do endereço cadastrado só
// interessa se ele é da instância europeia do Lever; a URL visitada sai sempre da
// plataforma e do identificador. Na página própria, o endereço é o que se visita.
func NewSource(platform, identifier, registeredURL string) Source {
	if platform == store.SourcePlatformPage {
		return Source{Platform: platform, URL: registeredURL}
	}
	// mesma leitura de store.DetectSourcePlatform
	u, err := url.Parse(strings.TrimSpace(registeredURL))
	return Source{Platform: platform, Identifier: identifier,
		EU: platform == Lever && err == nil && strings.ToLower(u.Hostname()) == "jobs.eu.lever.co"}
}

// Posting é uma vaga como a plataforma a publicou. Campo vazio: a plataforma não informou.
type Posting struct {
	ID        string
	Title     string
	URL       string // página pública da vaga
	Text      string // anúncio em texto puro
	Locations []string
	Country   string
	WorkMode  string // nas palavras da plataforma (ex.: "remote", "Hybrid")
	Contract  string // nas palavras da plataforma (ex.: "FullTime")
	Salary    string
	// Datas em RFC 3339. O Lever só informa a de criação, que não vale como publicação.
	PublishedAt string
	CreatedAt   string
}

var (
	validIdentifier = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

	ErrIdentifier = errors.New("identificador da página de vagas inválido")
	ErrPlatform   = errors.New("o hub não consegue ler esta página")
)

// Reading é uma leitura da fonte. Sem prova de que a lista acabou, Complete é falso e
// Reason diz por quê. Announced é quantas vagas a página anuncia; 0, não se sabe.
type Reading struct {
	Postings  []Posting
	Complete  bool
	Announced int
	Reason    string
}

type adapter func(ctx context.Context, c *Client, s Source) (Reading, error)

var adapters = map[string]adapter{
	Greenhouse: fetchGreenhouse,
	Lever:      fetchLever,
	Ashby:      fetchAshby,
}

// Fetch lê as vagas publicadas na fonte. Nas plataformas, resposta que falha, cortada ou
// fora do formato é erro; resposta boa que não prova o fim da lista é uma leitura
// incompleta. Para a página própria, ver readPage.
func (c *Client) Fetch(ctx context.Context, s Source) (Reading, error) {
	if s.Platform == store.SourcePlatformPage && s.URL != "" {
		return c.readPage(ctx, s.URL)
	}
	fetch, ok := adapters[s.Platform]
	if !ok {
		return Reading{}, ErrPlatform
	}
	if !validIdentifier.MatchString(s.Identifier) {
		return Reading{}, ErrIdentifier
	}
	out, err := fetch(ctx, c, s)
	if err != nil {
		return Reading{}, err
	}
	for _, p := range out.Postings {
		if err := p.check(); err != nil {
			return Reading{}, err
		}
	}
	return out, nil
}

// check acusa mudança de formato na plataforma, que não pode passar por vaga vazia.
func (p Posting) check() error {
	u, err := url.Parse(p.URL)
	if p.ID == "" || p.Title == "" || err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return fmt.Errorf("%w: vaga sem id, título ou endereço", ErrIncomplete)
	}
	return nil
}

// decodeList lê um array JSON um item por vez.
func decodeList[T any](d *json.Decoder, each func(T)) error {
	if t, err := d.Token(); err != nil || t != json.Delim('[') {
		return broken(err)
	}
	for d.More() {
		var item T
		if err := d.Decode(&item); err != nil {
			return broken(err)
		}
		each(item)
	}
	_, err := d.Token()
	if err != nil {
		return broken(err)
	}
	return nil
}

// decodeJobs lê {"jobs": [...], ...}: as vagas uma por vez, e os outros campos em rest.
func decodeJobs[T any](r io.Reader, each func(T), rest map[string]any) error {
	d := json.NewDecoder(r)
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return broken(err)
	}
	found := false
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return broken(err)
		}
		if key == "jobs" {
			found = true
			if err := decodeList(d, each); err != nil {
				return err
			}
			continue
		}
		target, wanted := rest[key.(string)]
		if !wanted {
			target = new(json.RawMessage)
		}
		if err := d.Decode(target); err != nil {
			return broken(err)
		}
	}
	if _, err := d.Token(); err != nil {
		return broken(err)
	}
	if !found {
		return fmt.Errorf("%w: resposta sem a lista de vagas", ErrIncomplete)
	}
	return nil
}

// broken mantém a causa (limite, tempo esgotado) e trata o resto como leitura incompleta.
func broken(err error) error {
	if err == nil {
		return fmt.Errorf("%w: formato inesperado", ErrIncomplete)
	}
	return fmt.Errorf("%w: %w", ErrIncomplete, err)
}
