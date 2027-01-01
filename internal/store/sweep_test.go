package store

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
)

// Quem é a empresa citada quando há duas com o mesmo nome (BR-054), em todas as combinações:
// página enviada, sites, quais esperam o usuário e se são acompanhadas.
func TestEmpresaCitadaEntreHomonimas(t *testing.T) {
	const (
		ofB  = "https://boards.greenhouse.io/exemplo-b"
		both = "https://boards.greenhouse.io/exemplo-ab"
		atB  = "https://b.example/vagas"
		ofA  = "https://b.example/antigas" // cadastrada na A, no site da B
		none = "https://boards.greenhouse.io/ninguem"

		a, b    = "A", "B"
		ask     = "envie pagina_de_vagas"
		refuse  = "cadastre a página de vagas só na empresa certa no hub; nada foi alterado"
		sites   = "A e B com site"
		onlyB   = "só a B com site"
		without = "nenhuma com site"
	)
	// esperado conforme quais esperam o usuário: nenhuma, só a A, só a B, as duas
	type want = [4]string
	var (
		noPage  = want{ask, a, b, ask}
		toA     = want{a, a, a, a}
		toB     = want{b, b, b, b}
		unknown = want{refuse, a, b, refuse}
	)
	table := []struct {
		name, page, sites string
		want              want
	}{
		{"sem página", "", sites, noPage},
		{"sem página", "", onlyB, noPage},
		{"sem página", "", without, noPage},
		{"página da B", ofB, sites, toB},
		{"página da B", ofB, onlyB, toB},
		{"página da B", ofB, without, toB},
		{"página cadastrada nas duas", both, sites, unknown},
		{"página cadastrada nas duas", both, onlyB, unknown},
		{"página cadastrada nas duas", both, without, unknown},
		{"página no site da B, de ninguém", atB, sites, toB},
		{"página no site da B, de ninguém", atB, onlyB, toB},
		{"página no site da B, sem o site cadastrado", atB, without, unknown},
		{"página da A no site da B", ofA, sites, toA},
		{"página da A no site da B", ofA, onlyB, toA},
		{"página da A no site da B", ofA, without, toA},
		{"página de ninguém", none, sites, unknown},
		{"página de ninguém", none, onlyB, unknown},
		{"página de ninguém", none, without, unknown},
	}

	type state struct {
		name, suggestion, refusedAt string
		watched                     bool
	}
	free := []state{{name: "no hub"}, {name: "acompanhada", watched: true}, {name: "recusada e acompanhada", suggestion: suggestionRefused, refusedAt: "2026-12-01", watched: true}}
	waiting := []state{{name: "sugerida", suggestion: suggestionOpen}, {name: "recusada", suggestion: suggestionRefused, refusedAt: "2026-12-01"}}

	snapshot := func(t *testing.T, d *sql.DB, id string) (out string) {
		t.Helper()
		if err := d.QueryRow(`SELECT watched || '|' || suggestion || '|' || refused_at || '|' ||
			COALESCE((SELECT group_concat(url || '=' || active) FROM company_sources s WHERE s.company_id = c.id), '')
			FROM companies c WHERE id = ?`, id).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return
	}

	// um banco só, com um dono por caso: criar 450 bancos custa caro
	s, d := newStore(t)
	owners := 0
	for _, row := range table {
		for pending, expect := range row.want {
			statesA, statesB := free, free
			if pending == 1 || pending == 3 {
				statesA = waiting
			}
			if pending >= 2 {
				statesB = waiting
			}
			for _, stateA := range statesA {
				for _, stateB := range statesB {
					name := fmt.Sprintf("%s, %s, A %s, B %s", row.name, row.sites, stateA.name, stateB.name)
					t.Run(name, func(t *testing.T) {
						owners++
						r := s.ForOwner(fmt.Sprintf("u%d", owners))
						ids := map[string]string{}
						for _, letter := range []string{a, b} {
							c, _, _, err := r.CreateCompany(ctx, "Empresa Exemplo", "https://"+strings.ToLower(letter)+".example")
							if err != nil {
								t.Fatal(err)
							}
							ids[letter] = c.ID
						}
						if ids[a] == ids[b] {
							t.Fatal("as duas viraram uma")
						}
						for letter, st := range map[string]state{a: stateA, b: stateB} {
							if _, err := d.Exec(`UPDATE companies SET suggestion = ?, refused_at = ?, watched = ? WHERE id = ?`,
								st.suggestion, st.refusedAt, st.watched, ids[letter]); err != nil {
								t.Fatal(err)
							}
							if row.sites == without || row.sites == onlyB && letter == a {
								if _, err := d.Exec(`UPDATE companies SET website = '', website_domain = '' WHERE id = ?`, ids[letter]); err != nil {
									t.Fatal(err)
								}
							}
						}
						for _, own := range []struct{ page, letter string }{{ofB, b}, {both, a}, {both, b}, {ofA, a}} {
							if own.page == row.page {
								if _, err := r.SuggestCompanySource(ctx, ids[own.letter], own.page); err != nil {
									t.Fatal(err)
								}
							}
						}
						before := map[string]string{a: snapshot(t, d, ids[a]), b: snapshot(t, d, ids[b])}

						// a conferência antes de abrir a página e a gravação decidem igual
						_, errCheck := r.CitedCompanyPage(ctx, "Empresa Exemplo", row.page)
						got, _, err := r.AddCitedCompany(ctx, "Empresa Exemplo", row.page)
						if expect != a && expect != b {
							for _, e := range []error{errCheck, err} {
								if e == nil || !strings.Contains(e.Error(), expect) {
									t.Errorf("erro = %v, quer %q", e, expect)
								}
							}
							for _, letter := range []string{a, b} {
								if after := snapshot(t, d, ids[letter]); after != before[letter] {
									t.Errorf("%s mudou: %s -> %s", letter, before[letter], after)
								}
							}
							return
						}
						other := a
						if expect == a {
							other = b
						}
						if errCheck != nil || err != nil || got.ID != ids[expect] || !got.Watched {
							t.Fatalf("empresa = %+v %v %v, quer a %s", got, errCheck, err, expect)
						}
						if row.page != "" && !strings.Contains(snapshot(t, d, ids[expect]), row.page+"=1") {
							t.Errorf("a página não ficou ligada na %s: %s", expect, snapshot(t, d, ids[expect]))
						}
						if after := snapshot(t, d, ids[other]); after != before[other] {
							t.Errorf("%s mudou: %s -> %s", other, before[other], after)
						}
					})
				}
			}
		}
	}
}
