package store

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// listing é uma vaga da empresa que o hub já tem, com o que serve para reconhecê-la.
type listing struct {
	id, url    string
	registered bool // está em jobs, sem linha na coleta
	place      norm.Place
}

// listings são as vagas de uma empresa, pelo título (BR-052).
type listings map[string][]*listing

// AbroadReason é o começo do motivo do corte "fora do Brasil", que o coletor grava.
const AbroadReason = "A vaga é fora do Brasil"

// vacancyPlace lê o lugar de uma vaga. A forma de trabalho da ficha que vem de um campo ou
// do título vale; a dita só no texto não afirma nada, mas separa de outra forma. O mesmo vale
// para o campo que se contradiz, como "Hybrid / On-site", e deixa a ficha vazia. O país vem
// dos campos guardados; sem eles, o motivo do corte diz se era de fora.
func vacancyPlace(location, facts, posting, reason string) norm.Place {
	var f struct {
		WorkMode struct{ Value, Origin string } `json:"work_mode"`
	}
	if json.Unmarshal([]byte(facts), &f) != nil {
		f.WorkMode.Value = ""
	}
	var seen struct {
		Country  string `json:"country"`
		WorkMode string `json:"work_mode"`
	}
	if json.Unmarshal([]byte(posting), &seen) != nil {
		seen.Country, seen.WorkMode = "", "" // vaga sem os campos guardados
		if strings.HasPrefix(reason, AbroadReason) {
			seen.Country = "fora"
		}
	}
	var p norm.Place
	switch {
	case f.WorkMode.Origin == "texto":
		p = norm.PlaceOf(location, "").Said(f.WorkMode.Value)
	case f.WorkMode.Value == "":
		p = norm.PlaceOf(location, "").Said(seen.WorkMode)
	default:
		p = norm.PlaceOf(location, f.WorkMode.Value)
	}
	return p.From(seen.Country)
}

// companyListings carrega o que o hub já tem da empresa da fonte, em qualquer situação e
// também na lixeira, só do mesmo dono. Empresas de mesmo nome contam como uma.
func (r *Repo) companyListings(ctx context.Context, q querier, src CompanySource) (listings, error) {
	const same = `SELECT c.id FROM companies c JOIN companies s ON s.owner_id = c.owner_id AND (s.id = c.id OR s.name_key = c.name_key)
		WHERE s.owner_id = ?1 AND s.id = ?2`
	rows, err := q.QueryContext(ctx, `SELECT id, title, location, facts, posting, reason, url, 0
		FROM found_jobs WHERE owner_id = ?1 AND company_id IN (`+same+`)
		UNION ALL
		SELECT id, title, location, '', '', '', url, 1
		FROM jobs j WHERE owner_id = ?1 AND company_id IN (`+same+`)
			AND NOT EXISTS (SELECT 1 FROM found_jobs f WHERE f.owner_id = j.owner_id AND f.url_key = j.url_key)
			AND NOT EXISTS (SELECT 1 FROM found_jobs f WHERE f.owner_id = j.owner_id AND f.job_id = j.id)`,
		r.owner, src.CompanyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := listings{}
	for rows.Next() {
		var l listing
		var title, location, facts, posting, reason string
		if err := rows.Scan(&l.id, &title, &location, &facts, &posting, &reason, &l.url, &l.registered); err != nil {
			return nil, err
		}
		l.place = vacancyPlace(location, facts, posting, reason)
		out.add(title, &l)
	}
	return out, rows.Err()
}

func (ls listings) add(title string, l *listing) {
	key := norm.SameTitleKey(title)
	ls[key] = append(ls[key], l)
}

// match devolve a vaga que é a mesma de j, ou nil: título e lugar, dentro da empresa. Do texto
// só entra a forma de trabalho, para separar. A da página da empresa vale mais que a de um site de vagas.
func (ls listings) match(j CollectedJob) (found *listing) {
	place := vacancyPlace(j.Location, j.Facts, j.Posting, j.Reason)
	for _, l := range ls[norm.SameTitleKey(j.Title)] {
		if !norm.SamePlace(place, l.place) {
			continue
		}
		if !norm.IsJobBoard(l.url) {
			return l
		}
		found = l
	}
	return found
}

// keepCompanyPage troca o endereço de um site de vagas pelo da página da empresa. A vaga é a
// mesma: situação, decisão, notas e o vínculo continuam.
func (r *Repo) keepCompanyPage(ctx context.Context, q querier, src CompanySource, l *listing, j CollectedJob, key string) error {
	url := norm.Text(j.URL)
	var err error
	if l.registered {
		_, err = q.ExecContext(ctx, `UPDATE jobs SET url = ?, url_key = ?, publish_address = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
			url, key, norm.PublishAddress(url), r.ts(), r.owner, l.id)
	} else {
		// a registrada a partir desta linha acompanha o endereço
		if _, err = q.ExecContext(ctx, `UPDATE jobs SET url = ?, url_key = ?, publish_address = ?, updated_at = ?
			WHERE owner_id = ? AND id = (SELECT job_id FROM found_jobs WHERE owner_id = ? AND id = ?)`,
			url, key, norm.PublishAddress(url), r.ts(), r.owner, r.owner, l.id); err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, `UPDATE found_jobs SET url = ?, url_key = ?, source_id = COALESCE(NULLIF(?, ''), source_id) WHERE owner_id = ? AND id = ?`,
			url, key, src.ID, r.owner, l.id)
	}
	l.url = url
	return err
}
