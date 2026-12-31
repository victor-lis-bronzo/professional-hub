package db

import (
	"database/sql"
	"strings"
	"testing"
)

func openBefore0018(t *testing.T) *sql.DB {
	t.Helper()
	return openBefore(t, "0018")
}

// openBefore abre um banco com as migrações anteriores à versão dada.
func openBefore(t *testing.T, version string) *sql.DB {
	t.Helper()
	d, err := sql.Open("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	d.SetMaxOpenConns(1)
	t.Cleanup(func() { d.Close() })

	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`CREATE TABLE schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL) STRICT`); err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() >= version {
			break
		}
		body, err := migrationsFS.ReadFile("migrations/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.Exec(string(body)); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		if _, err := d.Exec(`INSERT INTO schema_migrations VALUES (?, '')`, strings.TrimSuffix(e.Name(), ".sql")); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func seedCompany(t *testing.T, d *sql.DB, id, owner, name string) {
	t.Helper()
	_, err := d.Exec(
		`INSERT INTO companies (id, owner_id, name, name_key, website, website_domain, notes, created_at, updated_at)
		 VALUES (?, ?, ?, ?, '', '', '', '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z')`,
		id, owner, name, strings.ToLower(name),
	)
	if err != nil {
		t.Fatal(err)
	}
}

type seedJobRow struct {
	id, owner, company, title, createdAt, updatedAt string
	deletedAt                                       sql.NullString
	hoursScore                                      sql.NullInt64
	hoursNote, hoursOrigin                          string
	benefitsScore                                   sql.NullInt64
	benefitsNote, benefitsOrigin                    string
	qualityScore                                    sql.NullInt64
	qualityNote, qualityOrigin                      string
	companySize, companySizeOrigin                  string
	entryDecision                                   string
	myScore                                         sql.NullInt64
	compatScore                                     sql.NullInt64
	compatNote, compatOrigin                        string
}

func seedJob(t *testing.T, d *sql.DB, r seedJobRow) {
	t.Helper()
	_, err := d.Exec(
		`INSERT INTO jobs (
			id, owner_id, company_id, title, title_key, url, url_key, origin, status,
			created_at, updated_at, deleted_at,
			hours_score, hours_note, hours_origin,
			benefits_score, benefits_note, benefits_origin,
			quality_score, quality_note, quality_origin,
			company_size, company_size_origin,
			entry_decision, my_score, compat_score, compat_note, compat_origin
		) VALUES (?, ?, ?, ?, ?, ?, ?, 'agente', 'para_revisar',
		          ?, ?, ?,
		          ?, ?, ?,
		          ?, ?, ?,
		          ?, ?, ?,
		          ?, ?,
		          ?, ?, ?, ?, ?)`,
		r.id, r.owner, r.company, r.title, strings.ToLower(r.title),
		"https://example.com/jobs/"+r.id, "example.com/jobs/"+r.id,
		r.createdAt, r.updatedAt, r.deletedAt,
		r.hoursScore, r.hoursNote, r.hoursOrigin,
		r.benefitsScore, r.benefitsNote, r.benefitsOrigin,
		r.qualityScore, r.qualityNote, r.qualityOrigin,
		r.companySize, r.companySizeOrigin,
		r.entryDecision, r.myScore, r.compatScore, r.compatNote, r.compatOrigin,
	)
	if err != nil {
		t.Fatal(err)
	}
}

func nullInt(v int64) sql.NullInt64 { return sql.NullInt64{Int64: v, Valid: true} }

type ratingRow struct {
	id, origin, scope, note, createdAt string
	score                              sql.NullInt64
}

func getCompanyRating(t *testing.T, d *sql.DB, owner, company, kind string) ratingRow {
	t.Helper()
	var r ratingRow
	err := d.QueryRow(
		`SELECT id, score, note, origin, scope, created_at
		 FROM company_ratings
		 WHERE owner_id = ? AND company_id = ? AND kind = ?`,
		owner, company, kind,
	).Scan(&r.id, &r.score, &r.note, &r.origin, &r.scope, &r.createdAt)
	if err != nil {
		t.Fatalf("rating (%s, %s, %s): %v", owner, company, kind, err)
	}
	return r
}

func TestCompanyRatingsNewestAgentWins(t *testing.T) {
	d := openBefore0018(t)
	seedCompany(t, d, "c1", "u1", "Empresa Aurora")

	seedJob(t, d, seedJobRow{
		id: "j1", owner: "u1", company: "c1", title: "Dev Older",
		createdAt: "2026-12-01T10:00:00Z", updatedAt: "2026-12-02T10:00:00Z",
		hoursScore: nullInt(5), hoursNote: "antiga", hoursOrigin: "agente",
		benefitsScore: nullInt(4), benefitsNote: "antiga b", benefitsOrigin: "agente",
		qualityScore: nullInt(3), qualityNote: "antiga q", qualityOrigin: "agente",
		companySize: "media", companySizeOrigin: "agente",
	})
	seedJob(t, d, seedJobRow{
		id: "j2", owner: "u1", company: "c1", title: "Dev Newer",
		createdAt: "2026-12-10T10:00:00Z", updatedAt: "2026-12-11T10:00:00Z",
		hoursScore: nullInt(8), hoursNote: "nova", hoursOrigin: "agente",
		benefitsScore: nullInt(7), benefitsNote: "nova b", benefitsOrigin: "agente",
		qualityScore: nullInt(9), qualityNote: "nova q", qualityOrigin: "agente",
		companySize: "grande", companySizeOrigin: "agente",
	})

	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}

	checks := []struct {
		kind, id, note string
		score          int64
	}{
		{"horario", "mig-j2-horario", "nova", 8},
		{"beneficios", "mig-j2-beneficios", "nova b", 7},
		{"qualidade", "mig-j2-qualidade", "nova q", 9},
	}
	for _, tc := range checks {
		r := getCompanyRating(t, d, "u1", "c1", tc.kind)
		if r.id != tc.id || !r.score.Valid || r.score.Int64 != tc.score || r.note != tc.note ||
			r.origin != "agente" || r.scope != "nao_se_sabe" || r.createdAt != "2026-12-11T10:00:00Z" {
			t.Errorf("%s = %+v, want id=%s score=%d note=%q origin=agente scope=nao_se_sabe created_at=2026-12-11T10:00:00Z", tc.kind, r, tc.id, tc.score, tc.note)
		}
	}

	var size, sizeOrigin string
	var isTarget int
	var myScore sql.NullInt64
	var myNote string
	if err := d.QueryRow(`SELECT size, size_origin, my_score, my_note, is_target FROM companies WHERE id = 'c1'`).
		Scan(&size, &sizeOrigin, &myScore, &myNote, &isTarget); err != nil {
		t.Fatal(err)
	}
	if size != "grande" || sizeOrigin != "agente" || myScore.Valid || myNote != "" || isTarget != 0 {
		t.Errorf("company fields = (%q, %q, %v, %q, %d), want (grande, agente, NULL, '', 0)", size, sizeOrigin, myScore, myNote, isTarget)
	}
}

func TestCompanyRatingsUserWinsOverNewerAgent(t *testing.T) {
	d := openBefore0018(t)
	seedCompany(t, d, "c1", "u1", "Empresa Aurora")

	seedJob(t, d, seedJobRow{
		id: "j1", owner: "u1", company: "c1", title: "Dev User",
		createdAt: "2026-12-01T10:00:00Z", updatedAt: "2026-12-03T10:00:00Z",
		hoursScore: nullInt(6), hoursNote: "corrigida", hoursOrigin: "usuario",
		benefitsScore: nullInt(7), benefitsNote: "corrigida b", benefitsOrigin: "usuario",
		qualityScore: nullInt(8), qualityNote: "corrigida q", qualityOrigin: "usuario",
		companySize: "media", companySizeOrigin: "usuario",
	})
	seedJob(t, d, seedJobRow{
		id: "j2", owner: "u1", company: "c1", title: "Dev Newer Agent",
		createdAt: "2026-12-15T10:00:00Z", updatedAt: "2026-12-16T10:00:00Z",
		hoursScore: nullInt(9), hoursNote: "agente", hoursOrigin: "agente",
		benefitsScore: nullInt(9), benefitsNote: "agente b", benefitsOrigin: "agente",
		qualityScore: nullInt(9), qualityNote: "agente q", qualityOrigin: "agente",
		companySize: "grande", companySizeOrigin: "agente",
	})

	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}

	r := getCompanyRating(t, d, "u1", "c1", "horario")
	if r.id != "mig-j1-horario" || !r.score.Valid || r.score.Int64 != 6 || r.origin != "usuario" || r.scope != "nao_se_sabe" {
		t.Errorf("horario = %+v, want user rating from j1", r)
	}
	r = getCompanyRating(t, d, "u1", "c1", "beneficios")
	if r.id != "mig-j1-beneficios" || r.score.Int64 != 7 || r.origin != "usuario" {
		t.Errorf("beneficios = %+v, want user rating from j1", r)
	}
	r = getCompanyRating(t, d, "u1", "c1", "qualidade")
	if r.id != "mig-j1-qualidade" || r.score.Int64 != 8 || r.origin != "usuario" {
		t.Errorf("qualidade = %+v, want user rating from j1", r)
	}

	var size, sizeOrigin string
	if err := d.QueryRow(`SELECT size, size_origin FROM companies WHERE id = 'c1'`).Scan(&size, &sizeOrigin); err != nil {
		t.Fatal(err)
	}
	if size != "media" || sizeOrigin != "usuario" {
		t.Errorf("company size = (%q, %q), want (media, usuario)", size, sizeOrigin)
	}
}

func TestCompanyRatingsDivergentUserStaysAndAgentCleared(t *testing.T) {
	d := openBefore0018(t)
	seedCompany(t, d, "c1", "u1", "Empresa Aurora")

	// Older user rating (divergent from j2).
	seedJob(t, d, seedJobRow{
		id: "j1", owner: "u1", company: "c1", title: "Dev Exception",
		createdAt: "2026-12-01T10:00:00Z", updatedAt: "2026-12-01T12:00:00Z",
		hoursScore: nullInt(5), hoursNote: "excecao do time", hoursOrigin: "usuario",
		benefitsScore: nullInt(7), benefitsNote: "igual empresa", benefitsOrigin: "usuario",
		qualityNote: "sem dado neste time", qualityOrigin: "usuario",
		myScore: nullInt(9), compatScore: nullInt(8), compatNote: "bate bem", compatOrigin: "agente",
	})
	// Newer user rating (chosen for the company).
	seedJob(t, d, seedJobRow{
		id: "j2", owner: "u1", company: "c1", title: "Dev Chosen",
		createdAt: "2026-12-05T10:00:00Z", updatedAt: "2026-12-05T12:00:00Z",
		hoursScore: nullInt(8), hoursNote: "nota geral", hoursOrigin: "usuario",
		benefitsScore: nullInt(7), benefitsNote: "nota b", benefitsOrigin: "usuario",
		qualityScore: nullInt(6), qualityNote: "nota q", qualityOrigin: "usuario",
	})
	// Newest agent rating (must be cleared).
	seedJob(t, d, seedJobRow{
		id: "j3", owner: "u1", company: "c1", title: "Dev Agent",
		createdAt: "2026-12-10T10:00:00Z", updatedAt: "2026-12-10T12:00:00Z",
		hoursScore: nullInt(4), hoursNote: "agente h", hoursOrigin: "agente",
		benefitsScore: nullInt(3), benefitsNote: "agente b", benefitsOrigin: "agente",
		qualityScore: nullInt(2), qualityNote: "agente q", qualityOrigin: "agente",
	})

	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}

	// Chosen ratings are from j2.
	if got := getCompanyRating(t, d, "u1", "c1", "horario"); got.id != "mig-j2-horario" || got.score.Int64 != 8 {
		t.Errorf("company horario = %+v, want mig-j2-horario score 8", got)
	}

	// j1: divergent hours (5 != 8) stays, matching benefits (7 == 7) cleared,
	// divergent quality (NULL != 6) stays, my_score and compat_* untouched.
	var hScore, bScore, qScore, myScore, compatScore sql.NullInt64
	var hNote, hOrigin, bNote, bOrigin, qNote, qOrigin, compatNote, compatOrigin string
	if err := d.QueryRow(
		`SELECT hours_score, hours_note, hours_origin,
		        benefits_score, benefits_note, benefits_origin,
		        quality_score, quality_note, quality_origin,
		        my_score, compat_score, compat_note, compat_origin
		 FROM jobs WHERE id = 'j1'`,
	).Scan(&hScore, &hNote, &hOrigin, &bScore, &bNote, &bOrigin, &qScore, &qNote, &qOrigin, &myScore, &compatScore, &compatNote, &compatOrigin); err != nil {
		t.Fatal(err)
	}
	if !hScore.Valid || hScore.Int64 != 5 || hNote != "excecao do time" || hOrigin != "usuario" {
		t.Errorf("j1 hours = (%v, %q, %q), want divergent user exception kept", hScore, hNote, hOrigin)
	}
	if bScore.Valid || bNote != "" || bOrigin != "" {
		t.Errorf("j1 benefits = (%v, %q, %q), want cleared because score matches company", bScore, bNote, bOrigin)
	}
	if qScore.Valid || qNote != "sem dado neste time" || qOrigin != "usuario" {
		t.Errorf("j1 quality = (%v, %q, %q), want divergent NULL-vs-6 user note kept", qScore, qNote, qOrigin)
	}
	if !myScore.Valid || myScore.Int64 != 9 || !compatScore.Valid || compatScore.Int64 != 8 || compatNote != "bate bem" || compatOrigin != "agente" {
		t.Errorf("j1 preserved fields changed: my_score=%v compat=(%v, %q, %q)", myScore, compatScore, compatNote, compatOrigin)
	}

	// j2: matches chosen company scores -> cleared.
	for _, id := range []string{"j2", "j3"} {
		err := d.QueryRow(
			`SELECT hours_score, hours_note, hours_origin,
			        benefits_score, benefits_note, benefits_origin,
			        quality_score, quality_note, quality_origin
			 FROM jobs WHERE id = ?`, id,
		).Scan(&hScore, &hNote, &hOrigin, &bScore, &bNote, &bOrigin, &qScore, &qNote, &qOrigin)
		if err != nil {
			t.Fatal(err)
		}
		if hScore.Valid || hNote != "" || hOrigin != "" ||
			bScore.Valid || bNote != "" || bOrigin != "" ||
			qScore.Valid || qNote != "" || qOrigin != "" {
			t.Errorf("%s not cleared: h=(%v,%q,%q) b=(%v,%q,%q) q=(%v,%q,%q)",
				id, hScore, hNote, hOrigin, bScore, bNote, bOrigin, qScore, qNote, qOrigin)
		}
	}
}

func TestCompanyRatingsIgnoresTrashAndPreservesEntryDecision(t *testing.T) {
	d := openBefore0018(t)
	seedCompany(t, d, "c1", "u1", "Empresa Aurora")

	decisionLive := `{"hours":{"score":7,"min":6},"benefits":{"score":null,"min":5},"v":1}`
	decisionTrash := `{"hours":{"score":10,"min":6},"extra":"  keep bytes  "}`

	seedJob(t, d, seedJobRow{
		id: "j-live", owner: "u1", company: "c1", title: "Live",
		createdAt: "2026-12-01T10:00:00Z", updatedAt: "2026-12-01T10:00:00Z",
		hoursScore: nullInt(7), hoursNote: "ok", hoursOrigin: "agente",
		companySize: "media", companySizeOrigin: "agente",
		entryDecision: decisionLive,
	})
	seedJob(t, d, seedJobRow{
		id: "j-trash", owner: "u1", company: "c1", title: "Trashed",
		createdAt: "2026-12-20T10:00:00Z", updatedAt: "2026-12-20T10:00:00Z",
		deletedAt:  sql.NullString{String: "2026-12-21T00:00:00Z", Valid: true},
		hoursScore: nullInt(10), hoursNote: "lixeira", hoursOrigin: "usuario",
		companySize: "grande", companySizeOrigin: "usuario",
		entryDecision: decisionTrash,
	})

	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}

	r := getCompanyRating(t, d, "u1", "c1", "horario")
	if r.id != "mig-j-live-horario" || !r.score.Valid || r.score.Int64 != 7 || r.origin != "agente" {
		t.Errorf("horario = %+v, want live job only", r)
	}
	var size, sizeOrigin string
	if err := d.QueryRow(`SELECT size, size_origin FROM companies WHERE id = 'c1'`).Scan(&size, &sizeOrigin); err != nil {
		t.Fatal(err)
	}
	if size != "media" || sizeOrigin != "agente" {
		t.Errorf("size = (%q, %q), want (media, agente)", size, sizeOrigin)
	}

	var gotLive, gotTrash string
	d.QueryRow(`SELECT entry_decision FROM jobs WHERE id = 'j-live'`).Scan(&gotLive)
	d.QueryRow(`SELECT entry_decision FROM jobs WHERE id = 'j-trash'`).Scan(&gotTrash)
	if gotLive != decisionLive {
		t.Errorf("j-live entry_decision = %q, want %q", gotLive, decisionLive)
	}
	if gotTrash != decisionTrash {
		t.Errorf("j-trash entry_decision = %q, want %q", gotTrash, decisionTrash)
	}
}

func TestCompanyRatingsTwoOwnersNeverMix(t *testing.T) {
	d := openBefore0018(t)
	seedCompany(t, d, "c1", "u1", "Empresa Aurora")
	seedCompany(t, d, "c2", "u2", "Empresa Boreal")

	seedJob(t, d, seedJobRow{
		id: "j1", owner: "u1", company: "c1", title: "Dev U1",
		createdAt: "2026-12-01T10:00:00Z", updatedAt: "2026-12-02T10:00:00Z",
		hoursScore: nullInt(5), hoursNote: "u1", hoursOrigin: "usuario",
		companySize: "pequena", companySizeOrigin: "usuario",
	})
	seedJob(t, d, seedJobRow{
		id: "j2", owner: "u2", company: "c2", title: "Dev U2",
		createdAt: "2026-12-05T10:00:00Z", updatedAt: "2026-12-06T10:00:00Z",
		hoursScore: nullInt(9), hoursNote: "u2", hoursOrigin: "agente",
		companySize: "grande", companySizeOrigin: "agente",
	})

	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}

	r1 := getCompanyRating(t, d, "u1", "c1", "horario")
	r2 := getCompanyRating(t, d, "u2", "c2", "horario")
	if r1.id != "mig-j1-horario" || r1.score.Int64 != 5 || r1.origin != "usuario" {
		t.Errorf("u1 rating = %+v", r1)
	}
	if r2.id != "mig-j2-horario" || r2.score.Int64 != 9 || r2.origin != "agente" {
		t.Errorf("u2 rating = %+v", r2)
	}

	// Composite FK prevents linking u1's rating to u2's company.
	if _, err := d.Exec(
		`INSERT INTO company_ratings (id, owner_id, company_id, kind, score, note, origin, scope, created_at)
		 VALUES ('cross-owner', 'u1', 'c2', 'horario', 8, 'x', 'usuario', 'geral', '2026-12-20T00:00:00Z')`,
	); err == nil {
		t.Error("expected composite FK error when inserting cross-owner company rating")
	}

	// Check owner counts stay isolated.
	var n1, n2 int
	d.QueryRow(`SELECT COUNT(*) FROM company_ratings WHERE owner_id = 'u1'`).Scan(&n1)
	d.QueryRow(`SELECT COUNT(*) FROM company_ratings WHERE owner_id = 'u2'`).Scan(&n2)
	if n1 != 1 || n2 != 1 {
		t.Errorf("counts = (%d, %d), want (1, 1)", n1, n2)
	}

	var s1, s2 string
	d.QueryRow(`SELECT size FROM companies WHERE owner_id = 'u1' AND id = 'c1'`).Scan(&s1)
	d.QueryRow(`SELECT size FROM companies WHERE owner_id = 'u2' AND id = 'c2'`).Scan(&s2)
	if s1 != "pequena" || s2 != "grande" {
		t.Errorf("sizes = (%q, %q), want (pequena, grande)", s1, s2)
	}
}
