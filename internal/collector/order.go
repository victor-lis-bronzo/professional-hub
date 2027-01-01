package collector

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Pontos da ordem das vagas novas (resumo-e-ordem-das-novas).
const (
	pointsLevel    = 3
	pointsRemote   = 2
	pointsHybrid   = 1
	pointsContract = 1
	techMax        = 3
	// de cada 5 posições, a última é de quem espera há mais tempo
	waitingEvery = 5
)

var levelNames = map[string]string{"estagio": "Estágio", "junior": "Júnior", "pleno": "Pleno", "senior": "Sênior", "lideranca": "Liderança"}

// scored é uma vaga nova com os pontos e a frase deles.
type scored struct {
	job    store.FoundJob
	points int
	reason string
	since  time.Time
}

// Arrange completa o resumo, põe as vagas novas na ordem do hub, com a posição e o motivo,
// e deixa as outras depois, como vieram. A tela e o agente usam esta mesma ordem.
func Arrange(found []store.FoundJob, prefs store.Preferences, profile string, now time.Time) {
	mine := knownIn(profile)
	var interested, waiting []scored
	var others []store.FoundJob
	for _, j := range found {
		FillSummary(&j)
		if j.State != store.FoundNew {
			others = append(others, j)
			continue
		}
		s := scored{job: j}
		s.points, s.reason = score(j, prefs, mine)
		s.since, _ = time.Parse(time.RFC3339Nano, j.CreatedAt)
		if j.Interest {
			interested = append(interested, s)
		} else {
			waiting = append(waiting, s)
		}
	}
	// as com interesse ficam em grupo próprio, antes de todas; a posição continua na outra
	placed := place(found, interested, 0, now)
	placed += place(found, waiting, placed, now)
	copy(found[placed:], others)
}

// place ordena um grupo em found, depois das from vagas já colocadas, e diz quantas pôs.
func place(found []store.FoundJob, waiting []scored, from int, now time.Time) int {
	slices.SortStableFunc(waiting, func(a, b scored) int {
		return cmp.Or(b.since.Compare(a.since), strings.Compare(b.job.ID, a.job.ID))
	})
	best := slices.Clone(waiting)
	slices.SortStableFunc(best, func(a, b scored) int { return b.points - a.points })
	oldest := len(waiting) - 1 // waiting está da mais recente para a mais antiga
	placed := map[string]bool{}
	next := 0
	for position := 1; position <= len(waiting); position++ {
		var s scored
		if position%waitingEvery == 0 {
			for placed[waiting[oldest].job.ID] {
				oldest--
			}
			s = waiting[oldest]
			s.reason = waitingFor(now.Sub(s.since))
		} else {
			for placed[best[next].job.ID] {
				next++
			}
			s = best[next]
		}
		placed[s.job.ID] = true
		s.job.Order = &store.Order{Position: from + position, Reason: s.reason}
		found[from+position-1] = s.job
	}
	return len(waiting)
}

func waitingFor(d time.Duration) string {
	switch days := int(d.Hours() / 24); {
	case days < 1:
		return "Esperando desde hoje"
	case days == 1:
		return "Esperando há 1 dia"
	default:
		return fmt.Sprintf("Esperando há %d dias", days)
	}
}

// knownIn diz quais tecnologias da lista fixa o texto cita.
func knownIn(text string) (out []int) {
	for i, re := range known {
		if re.MatchString(text) {
			out = append(out, i)
		}
	}
	return
}

// score soma os pontos da vaga e diz o que mais pontuou.
func score(j store.FoundJob, prefs store.Preferences, mine []int) (points int, reason string) {
	var f Facts
	_ = json.Unmarshal(j.Facts, &f) // ficha ilegível: nada pontua

	level := ""
	// o título pode dizer um par ("Pleno/Sênior"), que a ficha deixa vazio
	said := levelTitle(j.Title) + "\n" + f.Level.Value
	for _, m := range tokenize(said).find(slices.Concat(levelWords, chosenLevelWords), notLeader) {
		if slices.Contains(prefs.Levels, m.option) && !negated(said, m.start) {
			level = levelNames[m.option]
			points += pointsLevel
			break
		}
	}
	mode := ""
	switch class := WorkModeClass(f.WorkMode.Value); {
	case class == modeRemote && slices.Contains(prefs.Modes, class):
		mode = "remoto"
		points += pointsRemote
	case class == "hibrido" && slices.Contains(prefs.Modes, class) && inChosenCity(f.Location.Value, prefs.Cities):
		mode = "híbrido"
		points += pointsHybrid
	}
	contractName := ""
	if class := contract.classOf(f.Contract.Value); class != "" && slices.Contains(prefs.Contracts, class) {
		contractName = f.Contract.Value
		points += pointsContract
	}
	var techs []string
	for _, t := range f.Technologies {
		if len(techs) < techMax && slices.ContainsFunc(mine, func(i int) bool { return known[i].MatchString(t.Value) }) {
			techs = append(techs, t.Value)
		}
	}
	points += len(techs)

	modePoints := map[string]int{"remoto": pointsRemote, "híbrido": pointsHybrid}[mode]
	switch {
	case level != "" && mode != "":
		reason = level + " e " + mode
	case level != "":
		reason = level
	case len(techs) > 0 && len(techs) >= modePoints:
		reason = "Usa " + listed(techs)
	case mode == "remoto":
		reason = "Remoto"
	case mode != "":
		reason = "Híbrido"
	default:
		reason = contractName
	}
	return points, reason
}

// listed junta como em uma frase: "Go, SQL e React".
func listed(values []string) string {
	if last := len(values) - 1; last > 0 {
		return strings.Join(values[:last], ", ") + " e " + values[last]
	}
	return strings.Join(values, "")
}

// inChosenCity diz se o local cita uma das cidades aceitas; sem cidades, qualquer uma vale.
func inChosenCity(place string, chosen []string) bool {
	if len(chosen) == 0 {
		return true
	}
	keys, ok := citiesChosen(chosen)
	if !ok { // uma região ou um nome que o hub não conhece: vale o texto escrito
		keys = nil
		for _, c := range chosen {
			keys = append(keys, norm.TitleKey(c))
		}
	}
	all := " " + norm.TitleKey(place) + " "
	return slices.ContainsFunc(keys, func(k string) bool { return k != "" && strings.Contains(all, " "+k+" ") })
}
