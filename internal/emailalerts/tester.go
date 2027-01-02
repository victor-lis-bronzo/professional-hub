package emailalerts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/dop251/goja"
)

// Limites de um teste.
const (
	MaxTestEmails = 5
	MaxTestBytes  = 1 << 20
	maxTestOutput = 2 << 20
	testTimeout   = 5 * time.Second
)

// ErrSlowReader: o teste não acabou a tempo.
var ErrSlowReader = fmt.Errorf("%w: a leitura demorou demais", ErrReader)

// Email é o que o leitor recebe.
type Email struct {
	From    string `json:"de"`
	Subject string `json:"assunto"`
	Date    string `json:"data"`
	Text    string `json:"texto"`
	HTML    string `json:"html"`
}

// Reading é o que o leitor fez com um e-mail: com_vagas, sem_vagas ou nao_leu.
type Reading struct {
	Outcome string `json:"outcome"`
	Jobs    []Job  `json:"jobs"`
	Error   string `json:"error"`
}

type testInput struct {
	Code   string  `json:"code"`
	Emails []Email `json:"emails"`
}

// Tester roda leitores em um processo separado, um por vez. Só matar o processo para uma expressão
// regular sem fim: Runtime.Interrupt não a interrompe.
type Tester struct {
	command []string
	turn    chan struct{}
}

// NewTester recebe o comando que roda RunTest; sem nenhum, é este mesmo programa com "reader-test".
func NewTester(command ...string) (*Tester, error) {
	if len(command) == 0 {
		self, err := os.Executable()
		if err != nil {
			return nil, err
		}
		command = []string{self, "reader-test"}
	}
	return &Tester{command: command, turn: make(chan struct{}, 1)}, nil
}

// Test confere o leitor e o roda em cada e-mail. Devolve o leitor como deve ser guardado e uma
// leitura por e-mail, na mesma ordem. Os e-mails não são guardados nem vão para o log.
func (t *Tester) Test(ctx context.Context, code string, emails []Email) (clean string, out []Reading, err error) {
	if clean, err = CheckReader(code); err != nil {
		return "", nil, err
	}
	if len(emails) == 0 || len(emails) > MaxTestEmails {
		return "", nil, fmt.Errorf("%w: mande de 1 a %d e-mails para o teste", ErrReader, MaxTestEmails)
	}
	size := 0
	for _, e := range emails {
		size += len(e.From) + len(e.Subject) + len(e.Date) + len(e.Text) + len(e.HTML)
	}
	if size > MaxTestBytes {
		return "", nil, fmt.Errorf("%w: os e-mails do teste passaram de 1 MB", ErrReader)
	}
	in, err := json.Marshal(testInput{clean, emails})
	if err != nil {
		return "", nil, err
	}
	select {
	case t.turn <- struct{}{}:
		defer func() { <-t.turn }()
	case <-ctx.Done():
		return "", nil, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, t.command[0], t.command[1:]...)
	cmd.Env = []string{} // nada do hub: nem senha, nem caminho do banco
	cmd.Dir = os.TempDir()
	cmd.Stdin = bytes.NewReader(in)
	var stdout capped
	cmd.Stdout = &stdout
	cmd.WaitDelay = time.Second
	err = cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", nil, ErrSlowReader
	}
	if err == nil {
		err = json.Unmarshal(stdout.Bytes(), &out)
	}
	if err != nil || len(out) != len(emails) {
		return "", nil, fmt.Errorf("%w: o teste parou no meio; o leitor usou memória demais ou chama a si mesmo sem parar", ErrReader)
	}
	for i := range out {
		if out[i].Outcome != "com_vagas" {
			continue
		}
		if why := CheckJobs(out[i].Jobs); why != "" {
			out[i] = Reading{Outcome: "nao_leu", Jobs: []Job{}, Error: why}
		}
	}
	return clean, out, nil
}

// capped guarda a saída até um limite.
// O Buffer não é embutido: o ReadFrom dele deixaria o io.Copy passar do limite.
type capped struct{ buf bytes.Buffer }

func (c *capped) Write(p []byte) (int, error) {
	if c.buf.Len()+len(p) > maxTestOutput {
		return 0, errors.New("saída grande demais")
	}
	return c.buf.Write(p)
}

func (c *capped) Bytes() []byte { return c.buf.Bytes() }

// RunTest é o lado de dentro do processo separado (`hub reader-test`): lê o pedido, roda o leitor e
// escreve as leituras.
func RunTest(in io.Reader, out io.Writer) error {
	limitMemory()
	var t testInput
	if err := json.NewDecoder(in).Decode(&t); err != nil {
		return err
	}
	vm := goja.New()
	vm.SetMaxCallStackSize(1000)
	if _, err := vm.RunString(common + "\nprotege()\nconst ALERTA = { ler: " + t.Code + "\n}\nconst testa = (json) => JSON.stringify(le(ALERTA, JSON.parse(json)))"); err != nil {
		return err
	}
	var testa func(string) (string, error)
	if err := vm.ExportTo(vm.Get("testa"), &testa); err != nil {
		return err
	}
	list := make([]json.RawMessage, 0, len(t.Emails))
	for _, e := range t.Emails {
		b, err := json.Marshal(e)
		if err != nil {
			return err
		}
		s, err := testa(string(b))
		if err != nil {
			return err
		}
		list = append(list, json.RawMessage(s))
	}
	return json.NewEncoder(out).Encode(list)
}
