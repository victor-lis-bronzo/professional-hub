package emailalerts

import (
	"os/exec"
	"strings"
	"testing"
)

// A parte fixa roda no Google, então é testada em Node, que usa o mesmo motor. Cada linha do
// arquivo de testes vira um teste daqui, para a rastreabilidade da wiki achar o id.
func TestParteFixa(t *testing.T) {
	out, err := exec.Command("node", "script/fixed_test.mjs").CombinedOutput()
	ran := 0
	for line := range strings.Lines(string(out)) {
		line = strings.TrimSpace(line)
		name, ok := strings.CutPrefix(line, "ok ")
		if !ok {
			if err == nil {
				t.Errorf("linha inesperada: %s", line)
			}
			continue
		}
		ran++
		t.Run("codigo-do-apps-script/"+name, func(*testing.T) {})
	}
	if !strings.Contains(fixedPart, "function blocos(") || !strings.Contains(fixedPart, "function instalar()") {
		t.Error("a parte fixa precisa dos dois arquivos")
	}
	if err != nil || ran == 0 {
		t.Fatalf("%v (o Node precisa estar instalado)\n%s", err, out)
	}
}
