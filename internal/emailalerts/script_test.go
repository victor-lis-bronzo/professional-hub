package emailalerts

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/dop251/goja"

	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

const nullReader = "function ler(email) { return null }"

// saveAlert guarda uma proposta do Claude e devolve o id e o que a tela mandaria ao conferir.
func saveAlert(t *testing.T, repo *store.Repo, in store.EmailAlertInput) (id, hash string) {
	t.Helper()
	in.Sample = []byte(`{"jobs":[]}`)
	id, err := repo.SaveEmailAlert(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	a, err := repo.GetEmailAlert(t.Context(), id, store.AlertKeyOK)
	if err != nil {
		t.Fatal(err)
	}
	return id, a.CodeHash()
}

func TestMontarCodigo(t *testing.T) {
	setup := func(t *testing.T) (*store.Repo, Script) {
		d, err := db.Open(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { d.Close() })
		return store.New(d).ForOwner("dono"), NewScript("https://hub.exemplo.dev/")
	}
	latest := func(t *testing.T, repo *store.Repo) store.CodeVersion {
		t.Helper()
		c, err := repo.LatestCode(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	approve := func(t *testing.T, repo *store.Repo, s Script, id, hash string) int {
		t.Helper()
		v, err := repo.ApproveEmailAlert(t.Context(), id, hash, s.Build)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	t.Run("codigo-do-apps-script/T4 código válido, com os leitores e sem a chave", func(t *testing.T) {
		repo, s := setup(t)
		for i, name := range []string{"LinkedIn", "Glassdoor"} {
			id, hash := saveAlert(t, repo, store.EmailAlertInput{Name: name, Senders: []string{"vagas" + name + "@example.com"}, Code: nullReader})
			if v := approve(t, repo, s, id, hash); v != i+1 {
				t.Errorf("versão %d", v)
			}
		}
		c := latest(t, repo)
		for _, want := range []string{"const VERSAO = 2\n", "const HUB = \"https://hub.exemplo.dev\"\n", "LinkedIn", "Glassdoor", "function instalar()"} {
			if !strings.Contains(c.Source, want) {
				t.Errorf("faltou %q", want)
			}
		}
		if strings.Count(c.Source, nullReader) != 2 || strings.Contains(c.Source, "hub_") {
			t.Error("leitores de menos, ou a chave no código")
		}
	})
	t.Run("codigo-do-apps-script/T5 versão nova só quando o texto muda", func(t *testing.T) {
		repo, s := setup(t)
		if err := s.Refresh(t.Context(), repo); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.LatestCode(t.Context()); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("sem alerta conferido não há código: %v", err)
		}
		id, hash := saveAlert(t, repo, store.EmailAlertInput{Name: "LinkedIn", Senders: []string{"vagas@example.com"}, Code: nullReader})
		approve(t, repo, s, id, hash)
		if v := approve(t, repo, s, id, hash); v != 1 {
			t.Errorf("segundo clique criou a versão %d", v)
		}
		name, yes, no := "Vagas do LinkedIn", true, false
		if err := repo.UpdateEmailAlert(t.Context(), id, store.EmailAlertPatch{Name: &name, Paused: &yes, Archive: &no}); err != nil {
			t.Fatal(err)
		}
		if err := s.Refresh(t.Context(), repo); err != nil {
			t.Fatal(err)
		}
		if v := latest(t, repo).Version; v != 1 {
			t.Errorf("nome, pausa e arquivamento criaram a versão %d", v)
		}
		moved := NewScript("https://outro.exemplo.dev")
		for range 2 {
			if err := moved.Refresh(t.Context(), repo); err != nil {
				t.Fatal(err)
			}
		}
		if c := latest(t, repo); c.Version != 2 || len(c.Adds) != 0 {
			t.Errorf("outro endereço: %d %v", c.Version, c.Adds)
		}
		_, hash = saveAlert(t, repo, store.EmailAlertInput{ID: id, Name: name, Senders: []string{"vagas@example.com"}, Code: "function ler(email) { return [] }"})
		if v := approve(t, repo, moved, id, hash); v != 3 || latest(t, repo).Adds[0] != name {
			t.Errorf("leitor novo: versão %d", v)
		}
	})
	t.Run("codigo-do-apps-script/T6 nome com aspas, barra e </script>", func(t *testing.T) {
		repo, s := setup(t)
		name := "Aspas \" ' ` \\ </script>"
		id, hash := saveAlert(t, repo, store.EmailAlertInput{Name: name, Senders: []string{"vagas@example.com"}, Code: nullReader})
		approve(t, repo, s, id, hash)
		vm := goja.New()
		if _, err := vm.RunString(latest(t, repo).Source); err != nil {
			t.Fatal(err)
		}
		got, err := vm.RunString("ALERTAS[0].nome")
		if err != nil || got.String() != name {
			t.Errorf("%v %v", got, err)
		}
	})
	t.Run("alertas-por-email/T16 conferir o que já mudou é recusado", func(t *testing.T) {
		repo, s := setup(t)
		in := store.EmailAlertInput{Name: "LinkedIn", Senders: []string{"vagas@example.com"}, Code: nullReader}
		id, seen := saveAlert(t, repo, in)
		in.ID, in.Senders = id, []string{"outro@example.com"}
		saveAlert(t, repo, in)
		if _, err := repo.ApproveEmailAlert(t.Context(), id, seen, s.Build); !errors.Is(err, store.ErrStale) {
			t.Errorf("outro remetente: %v", err)
		}
		in.Senders, in.Code = []string{"vagas@example.com"}, "function ler(email) { return [] }"
		saveAlert(t, repo, in)
		if _, err := repo.ApproveEmailAlert(t.Context(), id, seen, s.Build); !errors.Is(err, store.ErrStale) {
			t.Errorf("outro leitor: %v", err)
		}
		a, err := repo.GetEmailAlert(t.Context(), id, store.AlertKeyOK)
		if err != nil || a.ApprovedCode != "" || a.State != store.AlertToCheck {
			t.Errorf("%+v %v", a, err)
		}
		if _, err := repo.LatestCode(t.Context()); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("criou versão: %v", err)
		}
	})
	t.Run("codigo-do-apps-script/T5 texto do leitor não passa por endereço do hub", func(t *testing.T) {
		repo, s := setup(t)
		code := "function ler(email) { const a = `\nconst HUB = \"https://outro.exemplo.dev\"\n`; return null }"
		id, hash := saveAlert(t, repo, store.EmailAlertInput{Name: "LinkedIn", Senders: []string{"vagas@example.com"}, Code: code})
		approve(t, repo, s, id, hash)
		if err := NewScript("https://outro.exemplo.dev").Refresh(t.Context(), repo); err != nil {
			t.Fatal(err)
		}
		if v := latest(t, repo).Version; v != 2 {
			t.Errorf("endereço novo não criou versão: %d", v)
		}
	})
	t.Run("conferências e montagens ao mesmo tempo não repetem versão", func(t *testing.T) {
		repo, s := setup(t)
		id, hash := saveAlert(t, repo, store.EmailAlertInput{Name: "LinkedIn", Senders: []string{"vagas@example.com"}, Code: nullReader})
		together := func(f func() error) {
			var wg sync.WaitGroup
			for range 20 {
				wg.Go(func() {
					if err := f(); err != nil {
						t.Error(err)
					}
				})
			}
			wg.Wait()
		}
		together(func() error {
			v, err := repo.ApproveEmailAlert(t.Context(), id, hash, s.Build)
			if err == nil && v != 1 {
				err = fmt.Errorf("conferência deu a versão %d", v)
			}
			return err
		})
		moved := NewScript("https://outro.exemplo.dev")
		together(func() error { return moved.Refresh(t.Context(), repo) })
		if v := latest(t, repo).Version; v != 2 {
			t.Errorf("versão %d", v)
		}
	})
	t.Run("um dono não confere nem leva o leitor do outro", func(t *testing.T) {
		d, err := db.Open(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { d.Close() })
		st, s := store.New(d), NewScript("https://hub.exemplo.dev")
		one, other := st.ForOwner("dono"), st.ForOwner("outro")
		id, hash := saveAlert(t, one, store.EmailAlertInput{Name: "Só do primeiro", Senders: []string{"vagas@example.com"}, Code: nullReader})
		if _, err := other.ApproveEmailAlert(t.Context(), id, hash, s.Build); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("conferiu o alerta de outro: %v", err)
		}
		approve(t, one, s, id, hash)
		id, hash = saveAlert(t, other, store.EmailAlertInput{Name: "Do segundo", Senders: []string{"vagas@example.com"}, Code: nullReader})
		approve(t, other, s, id, hash)
		if c := latest(t, other); c.Version != 1 || strings.Contains(c.Source, "Só do primeiro") {
			t.Errorf("%d %s", c.Version, c.Source)
		}
	})
	t.Run("código que não é JavaScript desfaz a conferência", func(t *testing.T) {
		repo, s := setup(t)
		id, hash := saveAlert(t, repo, store.EmailAlertInput{Name: "LinkedIn", Senders: []string{"vagas@example.com"}, Code: "function ler(email) {"})
		if _, err := repo.ApproveEmailAlert(t.Context(), id, hash, s.Build); err == nil {
			t.Fatal("aceitou")
		}
		if a, _ := repo.GetEmailAlert(t.Context(), id, store.AlertKeyOK); a.ApprovedCode != "" || a.ApprovedVersion != 0 {
			t.Errorf("%+v", a)
		}
	})
}
