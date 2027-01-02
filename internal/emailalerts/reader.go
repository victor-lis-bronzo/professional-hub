// Package emailalerts cuida dos leitores dos alertas por e-mail: confere, testa e monta o código
// que roda no Google Apps Script (wiki/concepts/codigo-do-apps-script.md).
package emailalerts

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/dop251/goja"
	"github.com/dop251/goja/ast"
	"github.com/dop251/goja/file"
	"github.com/dop251/goja/parser"
	"github.com/dop251/goja/token"
)

// ErrReader: o leitor foi recusado. A mensagem diz a linha e o motivo.
var ErrReader = errors.New("o leitor não foi aceito")

// MaxReader é o tamanho máximo de um leitor, em caracteres.
const MaxReader = 20_000

// allowedNames é tudo o que o leitor pode usar sem ter criado. É uma lista do que pode: nome novo
// do Google nasce recusado. Só acrescente um nome com uma decisão na wiki.
var allowedNames = []string{"blocos", "texto", "link", "semTags",
	"String", "Number", "Array", "Math", "JSON", "RegExp", "Set", "Map", "Date",
	"parseInt", "parseFloat", "isNaN", "undefined", "NaN", "Infinity"}

// bannedProps levam de um valor qualquer até a criação de código ou até quem chamou o leitor.
var bannedProps = []string{"constructor", "prototype", "__proto__", "caller", "callee", "arguments",
	"__defineGetter__", "__defineSetter__", "__lookupGetter__", "__lookupSetter__"}

// CheckReader confere um leitor e devolve só a função, sem comentário nem espaço em volta. O
// resultado é o que se guarda, se testa e vai no código.
func CheckReader(code string) (string, error) {
	if utf8.RuneCountInString(code) > MaxReader {
		return "", fmt.Errorf("%w: passou de %d caracteres", ErrReader, MaxReader)
	}
	// O navegador e o Google leem estes sinais como comentário, e o goja não: o hub conferiria um
	// código e o Google rodaria outro.
	for _, mark := range []string{"<!--", "-->"} {
		if i := strings.Index(code, mark); i >= 0 {
			return "", fmt.Errorf(`%w: linha %d: não escreva %q; junte dois textos, como '<' + '!--'`, ErrReader, 1+strings.Count(code[:i], "\n"), mark)
		}
	}
	fs := new(file.FileSet)
	prog, err := parser.ParseFile(fs, "", code, 0, parser.WithDisableSourceMaps)
	if err != nil {
		var list parser.ErrorList
		if errors.As(err, &list) && len(list) > 0 {
			return "", fmt.Errorf("%w: linha %d: não é JavaScript válido (%s)", ErrReader, list[0].File.Position(list[0].Offset).Line, list[0].Message)
		}
		return "", fmt.Errorf("%w: não é JavaScript válido (%v)", ErrReader, err)
	}
	c := checker{fs: fs}
	fn := c.single(prog)
	if c.err == nil {
		c.push()
		c.declare(fn.Name)
		c.function(fn)
	}
	if c.err != nil {
		return "", c.err
	}
	// O goja/parser aceita nome repetido, "let let" e outros erros que só o compilador vê. O Google
	// recusa o arquivo inteiro por um deles.
	if err := compile(prog); err != nil {
		line, why := 1, err.Error()
		var se *goja.CompilerSyntaxError
		if errors.As(err, &se) && se.File != nil {
			line, why = se.File.Position(se.Offset).Line, se.Message
		}
		return "", fmt.Errorf("%w: linha %d: não é JavaScript válido (%s)", ErrReader, line, why)
	}
	return code[int(fn.Idx0())-1 : int(fn.Idx1())-1], nil
}

// compile faz as checagens de um script que o parser não faz, sem rodar nada.
func compile(prog *ast.Program) error {
	_, err := goja.CompileAST(prog, false)
	return err
}

type checker struct {
	fs     *file.FileSet
	scopes []map[string]bool
	err    error // o primeiro problema
}

func (c *checker) fail(at file.Idx, format string, a ...any) {
	if c.err == nil {
		c.err = fmt.Errorf("%w: linha %d: %s", ErrReader, c.fs.Position(at).Line, fmt.Sprintf(format, a...))
	}
}

// single exige um arquivo com uma função só: function ler(email) { … }
func (c *checker) single(p *ast.Program) *ast.FunctionLiteral {
	for _, s := range p.Body {
		if _, empty := s.(*ast.EmptyStatement); empty {
			continue
		}
		d, ok := s.(*ast.FunctionDeclaration)
		if !ok || len(p.Body) != 1 || d.Function.Name.Name != "ler" {
			c.fail(s.Idx0(), "o leitor é uma função só, chamada ler: function ler(email) { … }")
			return nil
		}
		if d.Function.ParameterList.Rest != nil || len(d.Function.ParameterList.List) != 1 {
			c.fail(s.Idx0(), "a função ler recebe um parâmetro só: email")
			return nil
		}
		return d.Function
	}
	c.fail(1, "o leitor é uma função só, chamada ler: function ler(email) { … }")
	return nil
}

func (c *checker) push() { c.scopes = append(c.scopes, map[string]bool{}) }
func (c *checker) pop()  { c.scopes = c.scopes[:len(c.scopes)-1] }

func (c *checker) declare(id *ast.Identifier) {
	if id != nil {
		c.scopes[len(c.scopes)-1][id.Name.String()] = true
	}
}

func (c *checker) own(name string) bool {
	return slices.ContainsFunc(c.scopes, func(s map[string]bool) bool { return s[name] })
}

// regexp recusa o que o goja engoliu: quando um comentário vem logo depois da expressão, ele lê o
// nome seguinte como se fosse a letra dela, e o nome some da árvore. O Google rodaria esse nome.
func (c *checker) regexp(e *ast.RegExpLiteral) {
	if strings.Trim(e.Flags, "dgimsuvy") != "" || !strings.HasPrefix(e.Literal, "/"+e.Pattern+"/"+e.Flags) {
		c.fail(e.Idx, "escreva a expressão regular com as letras coladas nela, como /a/g, e sem comentário logo depois")
	}
}

// name confere um nome lido.
func (c *checker) name(id ast.Identifier) {
	if n := id.Name.String(); !c.own(n) && !slices.Contains(allowedNames, n) {
		c.fail(id.Idx, "o leitor não pode usar %q; ele só lê o e-mail recebido, com %s", n, strings.Join(allowedNames[:4], ", "))
	}
}

func (c *checker) prop(at file.Idx, name string) {
	if slices.Contains(bannedProps, name) {
		c.fail(at, "o leitor não pode usar a propriedade %q", name)
	}
}

// bind declara os nomes de um alvo de let, const, var, parâmetro ou catch.
func (c *checker) bind(t ast.Expression) {
	switch t := t.(type) {
	case nil:
	case *ast.Identifier:
		c.declare(t)
	case *ast.AssignExpression: // valor padrão dentro de um padrão
		c.bind(t.Left)
	case *ast.ArrayPattern:
		for _, e := range t.Elements {
			c.bind(e)
		}
		c.bind(t.Rest)
	case *ast.ObjectPattern:
		for _, p := range t.Properties {
			switch p := p.(type) {
			case *ast.PropertyShort:
				c.declare(&p.Name)
			case *ast.PropertyKeyed:
				c.bind(p.Value)
			}
		}
		c.bind(t.Rest)
	}
}

func (c *checker) bindAll(list []*ast.Binding) {
	for _, b := range list {
		c.bind(b.Target)
	}
}

// block declara o que o bloco cria com let, const e function antes de conferir o que ele usa.
func (c *checker) block(list []ast.Statement) {
	for _, s := range list {
		switch s := s.(type) {
		case *ast.LexicalDeclaration:
			c.bindAll(s.List)
		case *ast.FunctionDeclaration:
			c.declare(s.Function.Name)
		}
	}
	for _, s := range list {
		c.stmt(s)
	}
}

func (c *checker) function(f *ast.FunctionLiteral) {
	if f.Async || f.Generator {
		c.fail(f.Function, "o leitor não pode usar função async nem geradora")
		return
	}
	c.strictRest(f.ParameterList, f.Body.List)
	c.push()
	defer c.pop()
	c.declare(f.Name)
	c.params(f.ParameterList, f.DeclarationList)
	c.block(f.Body.List)
}

// strictRest recusa "use strict" em função com parâmetro ...resto: o V8 não lê, e o goja aceita.
// Com valor padrão ou desestruturação, o compilador já recusa.
func (c *checker) strictRest(p *ast.ParameterList, body []ast.Statement) {
	if p.Rest == nil {
		return
	}
	for _, s := range body {
		e, ok := s.(*ast.ExpressionStatement)
		if !ok {
			return
		}
		text, ok := e.Expression.(*ast.StringLiteral)
		if !ok {
			return // acabaram as diretivas
		}
		if text.Literal == `"use strict"` || text.Literal == `'use strict'` {
			c.fail(text.Idx, `o leitor não pode usar "use strict" em função com ...`)
		}
	}
}

func (c *checker) params(p *ast.ParameterList, vars []*ast.VariableDeclaration) {
	c.bindAll(p.List)
	c.bind(p.Rest)
	for _, b := range p.List {
		c.target(b.Target)
		c.expr(b.Initializer)
	}
	c.target(p.Rest)
	// var vale no corpo inteiro, mas não no valor padrão de um parâmetro: lá o nome ainda é o de
	// fora. Por isso só é declarado depois.
	for _, v := range vars {
		c.bindAll(v.List)
	}
}

func (c *checker) bindings(list []*ast.Binding) {
	for _, b := range list {
		c.target(b.Target)
		c.expr(b.Initializer)
	}
}

// target confere onde se guarda um valor: só em nome criado pelo leitor.
func (c *checker) target(t ast.Expression) {
	switch t := t.(type) {
	case nil:
	case *ast.Identifier:
		if !c.own(t.Name.String()) {
			c.fail(t.Idx, "o leitor não pode mudar %q; crie a variável com let ou const", t.Name.String())
		}
	case *ast.AssignExpression:
		c.target(t.Left)
		c.expr(t.Right)
	case *ast.ArrayPattern:
		for _, e := range t.Elements {
			c.target(e)
		}
		c.target(t.Rest)
	case *ast.ObjectPattern:
		for _, p := range t.Properties {
			switch p := p.(type) {
			case *ast.PropertyShort:
				c.prop(p.Name.Idx, p.Name.Name.String())
				c.target(&p.Name)
				c.expr(p.Initializer)
			case *ast.PropertyKeyed:
				c.key(p)
				c.target(p.Value)
			}
		}
		c.target(t.Rest)
	default:
		c.fail(t.Idx0(), "o leitor não muda o que está dentro de um objeto ou lista; crie outro, ou use push e Map")
	}
}

func (c *checker) key(p *ast.PropertyKeyed) {
	s, ok := p.Key.(*ast.StringLiteral)
	_, num := p.Key.(*ast.NumberLiteral)
	switch {
	case p.Computed || !ok && !num:
		c.fail(p.Idx0(), "escreva o nome do campo, sem colchetes")
	case p.Kind == ast.PropertyKindGet || p.Kind == ast.PropertyKindSet:
		c.fail(p.Idx0(), "o leitor não pode usar get nem set")
	case ok:
		c.prop(p.Idx0(), s.Value.String())
	}
}

func (c *checker) exprs(list []ast.Expression) {
	for _, e := range list {
		c.expr(e)
	}
}

func (c *checker) expr(e ast.Expression) {
	if c.err != nil {
		return
	}
	switch e := e.(type) {
	case nil, *ast.NullLiteral, *ast.BooleanLiteral, *ast.NumberLiteral, *ast.StringLiteral:
	case *ast.RegExpLiteral:
		c.regexp(e)
	case *ast.Identifier:
		c.name(*e)
	case *ast.ArrayLiteral:
		c.exprs(e.Value)
	case *ast.ObjectLiteral:
		for _, p := range e.Value {
			switch p := p.(type) {
			case *ast.PropertyShort:
				if p.Initializer != nil { // { a = 1 } só existe em padrão; o goja aceita, o Google não
					c.fail(p.Name.Idx, "escreva o campo com dois-pontos, como { a: 1 }")
				}
				c.prop(p.Name.Idx, p.Name.Name.String())
				c.name(p.Name)
			case *ast.PropertyKeyed:
				c.key(p)
				c.expr(p.Value)
			default:
				c.expr(p)
			}
		}
	case *ast.SpreadElement:
		c.expr(e.Expression)
	case *ast.TemplateLiteral:
		if e.Tag != nil {
			c.fail(e.Idx0(), "o leitor não pode usar função colada a um texto com crase")
		}
		c.exprs(e.Expressions)
	case *ast.AssignExpression:
		c.target(e.Left)
		c.expr(e.Right)
	case *ast.BinaryExpression:
		c.expr(e.Left)
		c.expr(e.Right)
	case *ast.ConditionalExpression:
		c.expr(e.Test)
		c.expr(e.Consequent)
		c.expr(e.Alternate)
	case *ast.SequenceExpression:
		c.exprs(e.Sequence)
	case *ast.UnaryExpression:
		switch e.Operator {
		case token.DELETE:
			c.fail(e.Idx0(), "o leitor não pode usar delete")
		case token.INCREMENT, token.DECREMENT:
			c.target(e.Operand)
		default:
			c.expr(e.Operand)
		}
	case *ast.DotExpression:
		c.prop(e.Identifier.Idx, e.Identifier.Name.String())
		c.expr(e.Left)
	case *ast.BracketExpression:
		if _, ok := e.Member.(*ast.NumberLiteral); !ok {
			c.fail(e.LeftBracket, "entre colchetes só vai um número escrito, como m[1]; use .at(i), Map ou o nome do campo")
		}
		c.expr(e.Left)
	case *ast.OptionalChain:
		c.expr(e.Expression)
	case *ast.Optional:
		c.expr(e.Expression)
	case *ast.CallExpression:
		c.expr(e.Callee)
		c.exprs(e.ArgumentList)
	case *ast.NewExpression:
		c.expr(e.Callee)
		c.exprs(e.ArgumentList)
	case *ast.FunctionLiteral:
		c.function(e)
	case *ast.ArrowFunctionLiteral:
		if e.Async {
			c.fail(e.Start, "o leitor não pode usar função async nem geradora")
			return
		}
		if b, ok := e.Body.(*ast.BlockStatement); ok {
			c.strictRest(e.ParameterList, b.List)
		}
		c.push()
		defer c.pop()
		c.params(e.ParameterList, e.DeclarationList)
		switch b := e.Body.(type) {
		case *ast.ExpressionBody:
			c.expr(b.Expression)
		case *ast.BlockStatement:
			c.block(b.List)
		}
	default: // this, super, classe, await, yield, import e o que o JavaScript inventar
		c.fail(e.Idx0(), "o leitor não pode usar este comando (%s)", kindOf(e))
	}
}

func (c *checker) stmt(s ast.Statement) {
	if c.err != nil {
		return
	}
	switch s := s.(type) {
	case nil, *ast.EmptyStatement, *ast.BranchStatement:
	case *ast.BlockStatement:
		c.scoped(func() { c.block(s.List) })
	case *ast.ExpressionStatement:
		c.expr(s.Expression)
	case *ast.VariableStatement:
		c.bindings(s.List)
	case *ast.LexicalDeclaration:
		c.bindings(s.List)
	case *ast.FunctionDeclaration:
		c.function(s.Function)
	case *ast.ReturnStatement:
		c.expr(s.Argument)
	case *ast.ThrowStatement:
		c.expr(s.Argument)
	case *ast.IfStatement:
		c.expr(s.Test)
		c.stmt(s.Consequent)
		c.stmt(s.Alternate)
	case *ast.WhileStatement:
		c.expr(s.Test)
		c.stmt(s.Body)
	case *ast.DoWhileStatement:
		c.stmt(s.Body)
		c.expr(s.Test)
	case *ast.LabelledStatement:
		c.stmt(s.Statement)
	case *ast.ForStatement:
		c.scoped(func() {
			switch i := s.Initializer.(type) {
			case nil:
			case *ast.ForLoopInitializerLexicalDecl:
				c.bindAll(i.LexicalDeclaration.List)
				c.bindings(i.LexicalDeclaration.List)
			case *ast.ForLoopInitializerVarDeclList:
				c.bindings(i.List)
			case *ast.ForLoopInitializerExpression:
				c.expr(i.Expression)
			default:
				c.fail(s.For, "o leitor não pode usar este for")
			}
			c.expr(s.Test)
			c.expr(s.Update)
			c.stmt(s.Body)
		})
	case *ast.ForOfStatement:
		if s.Await {
			c.fail(s.For, "o leitor não pode usar await")
		}
		c.forInto(s.Into, s.Source, s.Body)
	case *ast.ForInStatement:
		c.forInto(s.Into, s.Source, s.Body)
	case *ast.SwitchStatement:
		c.expr(s.Discriminant)
		c.scoped(func() {
			var all []ast.Statement
			for _, k := range s.Body {
				all = append(all, k.Consequent...)
			}
			c.block(all)
			for _, k := range s.Body {
				c.expr(k.Test)
			}
		})
	case *ast.TryStatement:
		c.stmt(s.Body)
		if s.Catch != nil {
			c.scoped(func() {
				if s.Catch.Parameter != nil {
					c.bind(s.Catch.Parameter)
					c.target(s.Catch.Parameter)
				}
				c.block(s.Catch.Body.List)
			})
		}
		if s.Finally != nil {
			c.stmt(s.Finally)
		}
	default: // with, debugger, classe
		c.fail(s.Idx0(), "o leitor não pode usar este comando (%s)", kindOf(s))
	}
}

func (c *checker) forInto(into ast.ForInto, source ast.Expression, body ast.Statement) {
	c.scoped(func() {
		switch i := into.(type) {
		case *ast.ForIntoVar: // o JavaScript aceita for (var x = valor in …)
			c.bindings([]*ast.Binding{i.Binding})
		case *ast.ForDeclaration:
			c.bind(i.Target)
			c.target(i.Target)
		case *ast.ForIntoExpression:
			c.target(i.Expression)
		default:
			c.fail(into.Idx0(), "o leitor não pode usar este for")
		}
		c.expr(source)
		c.stmt(body)
	})
}

func (c *checker) scoped(fn func()) {
	c.push()
	defer c.pop()
	fn()
}

var kinds = map[string]string{"ThisExpression": "this", "SuperExpression": "super", "ClassLiteral": "class", "ClassDeclaration": "class",
	"AwaitExpression": "await", "YieldExpression": "yield", "DebuggerStatement": "debugger", "WithStatement": "with", "MetaProperty": "new.target"}

func kindOf(n ast.Node) string {
	t := strings.TrimPrefix(fmt.Sprintf("%T", n), "*ast.")
	if k := kinds[t]; k != "" {
		return k
	}
	return t
}
