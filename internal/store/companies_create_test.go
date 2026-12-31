package store

import "testing"

func create(t *testing.T, r *Repo, name, site string) (Company, bool, []Warning) {
	t.Helper()
	c, created, warns, err := r.CreateCompany(t.Context(), name, site)
	if err != nil {
		t.Fatalf("CreateCompany(%q, %q): %v", name, site, err)
	}
	return c, created, warns
}

// Sites de LinkedIn e de sistemas de recrutamento são de muita gente: o endereço da empresa
// é o que vem depois do domínio, e não o domínio.
func TestEmpresasDoMesmoLinkedInOuGupyNaoSeJuntam(t *testing.T) {
	for name, sites := range map[string][2]string{
		"linkedin": {"https://www.linkedin.com/company/aurora", "https://www.linkedin.com/company/borealis"},
		"gupy":     {"https://aurora.gupy.io", "https://borealis.gupy.io"},
	} {
		r := newRepo(t)
		a, _, _ := create(t, r, "Empresa Aurora", sites[0])
		b, created, _ := create(t, r, "Empresa Borealis", sites[1])
		if !created || a.ID == b.ID {
			t.Errorf("%s: as duas empresas viraram uma (%v)", name, created)
		}
	}
}

func TestEmpresaGravadaComDominioAntigoEhReconhecida(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("a")
	a, _, _ := create(t, r, "Empresa Aurora", "https://aurora.gupy.io")
	// antes, a coluna guardava só o domínio, o mesmo para todas as empresas do Gupy
	if _, err := d.Exec(`UPDATE companies SET website_domain = 'gupy.io' WHERE id = ?`, a.ID); err != nil {
		t.Fatal(err)
	}
	again, created, _ := create(t, r, "Aurora", "https://aurora.gupy.io")
	if created || again.ID != a.ID {
		t.Errorf("a empresa de domínio antigo foi duplicada: created=%v", created)
	}
	other, created, _ := create(t, r, "Empresa Borealis", "https://borealis.gupy.io")
	if !created || other.ID == a.ID {
		t.Errorf("outra empresa do mesmo Gupy foi juntada à primeira")
	}
}

func TestMesmoDominioProprioEhAMesmaEmpresa(t *testing.T) {
	r := newRepo(t)
	a, _, _ := create(t, r, "Empresa Aurora", "https://aurora.example.com")
	b, created, _ := create(t, r, "Aurora Tecnologia", "https://www.aurora.example.com/carreiras")
	if created || a.ID != b.ID {
		t.Errorf("mesmo domínio próprio deveria ser a mesma empresa (created=%v)", created)
	}
}

func TestMesmoLinkedInEhAMesmaEmpresa(t *testing.T) {
	r := newRepo(t)
	a, _, _ := create(t, r, "Aurora", "https://www.linkedin.com/company/aurora")
	b, created, _ := create(t, r, "Aurora Tecnologia", "https://br.linkedin.com/company/Aurora/?trk=x")
	if created || a.ID != b.ID {
		t.Errorf("o mesmo LinkedIn deveria ser a mesma empresa (created=%v)", created)
	}
}

func TestMesmoNomeEmLinkedInsDiferentesSaoDuasComAviso(t *testing.T) {
	r := newRepo(t)
	a, _, _ := create(t, r, "Aurora", "https://www.linkedin.com/company/aurora-br")
	b, created, warns := create(t, r, "Aurora", "https://www.linkedin.com/company/aurora-us")
	if !created || a.ID == b.ID || len(warns) != 1 {
		t.Errorf("created=%v, avisos=%v", created, warns)
	}
}
