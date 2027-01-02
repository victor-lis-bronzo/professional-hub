package store

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// A varrida (REQ-012): o agente olha as páginas que o hub não lê, sugere empresas e adiciona a
// que o usuário citou.

// sweepPhrase é o pedido como a busca o mostra.
const sweepPhrase = "Dá uma varrida nas empresas"

// SweepPage é uma página de vagas que o agente pode olhar.
type SweepPage struct {
	ID      string `json:"id"`
	Company string `json:"empresa"`
	URL     string `json:"url"`
	Reason  string `json:"motivo"`
}

// SweepPages lista as páginas ativas das empresas acompanhadas que o hub não lê, ou não
// conseguiu ler por inteiro. As de sites que proíbem agentes ficam fora.
func (r *Repo) SweepPages(ctx context.Context) (out []SweepPage, err error) {
	out = []SweepPage{}
	all, err := r.ListWatchlist(ctx, false)
	if err != nil {
		return nil, err
	}
	for _, e := range all {
		if u, err := url.Parse(e.URL); err != nil || RobotsForbidden(u.Hostname()) {
			continue
		}
		reason := ""
		switch {
		case e.Platform == SourcePlatformPage:
			reason = "o hub não lê esta página"
		case e.LastResult == SourceResultError:
			reason = "o hub não conseguiu ler: " + e.ErrorText
		case e.LastResult == SourceResultPartial:
			reason = "o hub só leu parte das vagas"
		default:
			continue
		}
		out = append(out, SweepPage{ID: e.ID, Company: e.CompanyName, URL: e.URL, Reason: reason})
	}
	return out, nil
}

// openSweep devolve a varrida em andamento, ou abre uma. Como o pedido de busca, ela encerra
// depois de uma hora sem chamada.
func (r *Repo) openSweep(ctx context.Context, q querier) (string, error) {
	id, open, err := r.openRequest(ctx, q, SearchSweep)
	if err != nil {
		return "", err
	}
	now := r.ts()
	if !open {
		id = r.newID()
		_, err = q.ExecContext(ctx, `INSERT INTO searches (id, owner_id, kind, phrase, started_at, ended_at) VALUES (?,?,?,?,?,?)`,
			id, r.owner, SearchSweep, sweepPhrase, now, now)
		return id, err
	}
	_, err = q.ExecContext(ctx, `UPDATE searches SET ended_at = ? WHERE owner_id = ? AND id = ?`, now, r.owner, id)
	return id, err
}

// noteSweepCompany conta na varrida a empresa sugerida, uma vez só.
func (r *Repo) noteSweepCompany(ctx context.Context, q querier, companyID string) error {
	id, err := r.openSweep(ctx, q)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO search_companies (owner_id, search_id, company_id) VALUES (?,?,?)
		ON CONFLICT DO NOTHING`, r.owner, id, companyID)
	return err
}

// recordSweepPage junta uma página olhada à varrida. Reenviada, não soma de novo.
func (r *Repo) recordSweepPage(ctx context.Context, q querier, search string, src CompanySource, p pageReading) error {
	_, err := q.ExecContext(ctx, `INSERT INTO search_pages
		(owner_id, search_id, source_id, company_name, url, read_count, problem, error_text, read_ok)
		VALUES (?, ?, ?, (SELECT name FROM companies WHERE owner_id = ? AND id = ?), ?, ?, ?, ?, ?)
		ON CONFLICT (owner_id, search_id, source_id) DO UPDATE SET
			read_ok = max(read_ok, excluded.read_ok),
			read_count = max(read_count + ?, excluded.read_count),
			problem = excluded.problem, error_text = excluded.error_text`,
		r.owner, search, src.ID, r.owner, src.CompanyID, src.URL, p.count, p.problem, p.errText, p.problem != ProblemFailed, len(p.inserted))
	return err
}

// RecordSweep guarda o que o agente achou em uma página: as vagas entram como na leitura do
// hub, achadas pelo Claude, e a página entra na varrida. count é quantas vagas ele viu. Só a
// página que o hub não lê muda de "O Claude viu em": na que o hub lê, a falha dele continua à
// vista (BR-043). added são as que entraram em Novas, e cut as que o corte tirou.
func (r *Repo) RecordSweep(ctx context.Context, sourceID string, count int, jobs []CollectedJob) (added, cut int, err error) {
	err = r.tx(ctx, func(q querier) error {
		src, e := r.getCompanySource(ctx, q, sourceID)
		if e != nil {
			return e
		}
		search, e := r.openSweep(ctx, q)
		if e != nil {
			return e
		}
		read := pageReading{count: count}
		if read.inserted, e = r.insertRead(ctx, q, src, jobs, FoundByClaude); e != nil {
			return e
		}
		if e = r.recordSweepPage(ctx, q, search, src, read); e != nil {
			return e
		}
		added, cut = 0, 0
		for _, id := range read.inserted {
			if _, e = q.ExecContext(ctx, `INSERT INTO search_jobs (owner_id, found_id, search_id, title, url, cut_kind, reason, in_doubt)
				SELECT owner_id, id, ?, title, url, cut_kind, reason, in_doubt FROM found_jobs WHERE owner_id = ? AND id = ?`,
				search, r.owner, id); e != nil {
				return e
			}
			f, e := r.getFoundJob(ctx, q, id)
			if e != nil {
				return e
			}
			if f.State == FoundFiltered {
				cut++
			} else {
				added++
			}
		}
		if src.Platform != SourcePlatformPage {
			return nil
		}
		return r.saveSourceCheck(ctx, q, src, true, count, "")
	})
	return
}

// RecordSweepFailure guarda na varrida que o agente não conseguiu olhar a página. A página não
// muda: ele não a viu.
func (r *Repo) RecordSweepFailure(ctx context.Context, sourceID, reason string) error {
	return r.tx(ctx, func(q querier) error {
		src, e := r.getCompanySource(ctx, q, sourceID)
		if e != nil {
			return e
		}
		search, e := r.openSweep(ctx, q)
		if e != nil {
			return e
		}
		return r.recordSweepPage(ctx, q, search, src, pageReading{problem: ProblemFailed, errText: norm.Text(reason)})
	})
}

// pending diz se k ainda espera o usuário: sugerida, ou recusada e não acompanhada.
func (k *knownCompany) pending() bool {
	return k.suggestion == suggestionOpen || k.refusedAt != "" && !k.watched
}

// citedCompany confere o pedido de adicionar a empresa que o usuário citou e escolhe de quem
// se fala; nil é empresa nova. A página que já é de uma empresa com outro nome é recusada.
// Entre as de mesmo nome vale a dona da página enviada; sem dona, a do site da página; depois
// a única que espera o usuário. Sem como decidir, o pedido é recusado.
func (r *Repo) citedCompany(ctx context.Context, q querier, name, page string) (*knownCompany, error) {
	key := norm.NameKey(name)
	if key == "" {
		return nil, invalid("nome da empresa vazio")
	}
	if page != "" {
		u, err := url.Parse(page)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || !strings.Contains(u.Hostname(), ".") {
			return nil, invalid("endereço da página de vagas inválido: use um endereço https completo")
		}
	}
	known, err := r.knownCompanies(ctx, q)
	if err != nil {
		return nil, err
	}
	var named, owners []*knownCompany
	var other string
	id := identify("", "", page)
	for _, k := range known {
		switch owns := page != "" && k.same(id); {
		case k.nameKey == key:
			named = append(named, k)
			if owns {
				owners = append(owners, k)
			}
		case owns && other == "":
			other = k.name
		}
	}
	switch {
	case len(owners) > 0:
		named = owners
	case other != "":
		return nil, fmt.Errorf("%w: esta página já está na %s; nada foi alterado", ErrTransition, other)
	case page != "":
		site, onSite := norm.CompanySite(page), []*knownCompany{}
		for _, k := range named {
			if site != "" && k.domain == site {
				onSite = append(onSite, k)
			}
		}
		if len(onSite) > 0 {
			named = onSite
		}
	}
	switch len(named) {
	case 0:
		return nil, nil
	case 1:
		return named[0], nil
	}
	var waiting []*knownCompany
	for _, k := range named {
		if k.pending() {
			waiting = append(waiting, k)
		}
	}
	switch {
	case len(waiting) == 1:
		return waiting[0], nil
	case page == "":
		return nil, invalid("há mais de uma empresa chamada %s: envie pagina_de_vagas para dizer qual é", named[0].name)
	}
	return nil, invalid("há mais de uma empresa chamada %s e a página não diz qual é: cadastre a página de vagas só na empresa certa no hub; nada foi alterado", named[0].name)
}

// CitedCompanyPage recusa, antes de abrir qualquer endereço, o pedido que não pode ser
// atendido, e devolve a página a testar: a enviada ou, sem ela, a da sugestão da empresa, se
// o usuário não a removeu.
func (r *Repo) CitedCompanyPage(ctx context.Context, name, page string) (out string, err error) {
	name, out = norm.Text(name), strings.TrimSpace(page)
	err = r.read(ctx, func(q querier) error {
		k, e := r.citedCompany(ctx, q, name, out)
		if e != nil || out != "" || k == nil || !k.pending() {
			return e
		}
		s, e := r.suggestionRow(ctx, q, k.id)
		if e != nil {
			return e
		}
		src, e := r.sourceByURL(ctx, q, k.id, s.page)
		if errors.Is(e, ErrNotFound) {
			return nil
		}
		out = src.URL
		return e
	})
	return
}

// AddCitedCompany acompanha a empresa que o usuário citou pelo nome (BR-054), criando-a se não
// existe (BR-005), com a página de vagas. É o único caminho que traz de volta uma recusada.
func (r *Repo) AddCitedCompany(ctx context.Context, name, page string) (c Company, warns []Warning, err error) {
	name, page = norm.Text(name), strings.TrimSpace(page)
	err = r.tx(ctx, func(q querier) error {
		k, e := r.citedCompany(ctx, q, name, page)
		if e != nil {
			return e
		}
		if k != nil {
			c, e = r.getCompany(ctx, q, k.id)
		} else {
			c, _, warns, e = r.ensureCompany(ctx, q, name, "", "")
		}
		if e != nil {
			return e
		}
		if _, e = r.keepListed(ctx, q, c.ID); e != nil {
			return e
		}
		if page == "" {
			s, e := r.suggestionRow(ctx, q, c.ID)
			if e != nil {
				return e
			}
			// só a sugestão que ainda vale: a aceita não religa a página que o usuário desligou
			if s.state == suggestionOpen || s.refusedAt != "" && !c.Watched {
				page = s.page
			}
		} else {
			_, e := r.sourceByURL(ctx, q, c.ID, page)
			if errors.Is(e, ErrNotFound) {
				platform, identifier := DetectSourcePlatform(page)
				_, e = q.ExecContext(ctx, `INSERT INTO company_sources
					(id, owner_id, company_id, url, platform, identifier, active, created_by, created_at)
					VALUES (?,?,?,?,?,?,0,?,?)`, r.newID(), r.owner, c.ID, page, platform, identifier, ActorAgent, r.ts())
			}
			if e != nil {
				return e
			}
		}
		if !c.Watched {
			if _, e = r.watchWithPage(ctx, q, c.ID, page, ActorAgent); e != nil {
				return e
			}
		} else if src, e := r.sourceByURL(ctx, q, c.ID, page); e == nil && !src.Active {
			if _, e = q.ExecContext(ctx, `UPDATE company_sources SET active = 1, active_changed_by = ? WHERE owner_id = ? AND id = ?`,
				ActorAgent, r.owner, src.ID); e != nil {
				return e
			}
		} else if e != nil && !errors.Is(e, ErrNotFound) {
			return e
		}
		if e = r.endSuggestion(ctx, q, c.ID); e != nil {
			return e
		}
		c, e = r.getCompany(ctx, q, c.ID)
		return e
	})
	return
}
