---
title: "Construir template de CV em Typst perfeito para ATS e adaptável a campos vazios"
type: task
status: in-progress
vertical: "vagas"
priority: high
depends_on: []
implements: [BR-014, BR-015, BR-016, BR-018, REQ-006]
github_issue: 20
sources: [raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md]
related: ["[[2026-12-21-cv-em-typst]]", "[[2026-12-21-template-de-cv-no-mcp]]", "[[regras-de-publicacao]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Construir template de CV em Typst perfeito para ATS e adaptável a campos vazios

## Contexto e Objetivo
Ver [[2026-12-21-cv-em-typst]] e [[2026-12-21-template-de-cv-no-mcp]].

## Critérios de Aceite
- [x] Template Typst de coluna única, fonte padrão, seções com nomes convencionais; lê os dados de um JSON (nunca por concatenação de texto)
- [x] Campo opcional vazio ou ausente some com seu rótulo; seção sem conteúdo some com o título; sem marcadores vazios nem "N/A"
- [x] Normalização dos valores (espaços, `""`, `null`, `N/A`, `-` valem como vazio)
- [x] Testes com três conjuntos de dados: completo, mínimo e patológico (vazios, só espaços, texto longo)
- [x] O mesmo template gera o mesmo texto no CLI do Typst (testes) e no typst.ts (navegador), com versões fixas
- [x] PDF com tags (`--pdf-standard ua-1` avaliado)
- [x] Verificação com `pdftotext`: ordem correta, sem caracteres quebrados, sem título órfão nem texto de enchimento
- [ ] Testado com PDFs reais em pelo menos dois analisadores de currículo
- [x] Teste comparativo com LaTeX, resultado registrado na wiki
- [x] Fatos só do dossiê, respeitando as regras de publicação

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega (parcial)
- Template `templates/cv/v1/cv.typ` (lê `data.json`), fixtures `completo`, `minimo` e `patologico` (dados fictícios) e pacote Go `templates/cv` que embute a versão (`cvtemplate.V1`).
- Testes (`go test ./templates/...`): ordem das seções, título nunca órfão, sem marcador vazio nem "N/A", ligaduras e acentos, texto longo sem perda de palavras, PDF com tags e compilando em `--pdf-standard ua-1`, e **dois extratores independentes** (`pdftotext` e `pypdf`) concordando palavra por palavra.
- Compatibilidade de compiladores: texto idêntico no CLI do Typst 0.15.1 e no **typst.ts 0.7.0** (núcleo Typst 0.14.2), compilado em WASM com fontes dos assets do typst.ts (`templates/cv/tools/compare-typstts.mjs`). Fixado em `cvtemplate.Compiler`. A checagem rodou em Node, com o mesmo WASM do navegador; falta repetir dentro de um navegador real quando a tela de pré-visualização existir.
- Comparativo com LaTeX registrado em [[2026-12-21-cv-em-typst]].
- Dados ausentes do mínimo (nome, e-mail, experiência ou formação) são recusados no servidor, não no template: task [[servir-template-cv-mcp]] (#26) e [[servidor-mcp-hub]] (#13).

## Pendente
- [ ] Testado com PDFs reais em pelo menos dois analisadores de currículo (serviços como Jobscan ou Affinda exigem envio manual do PDF; os extratores de texto acima não substituem um analisador de currículo). Ação do usuário: subir `completo.pdf` gerado pelo template em dois analisadores e registrar o resultado.
- Tentativa local (2026-12-21): `pyresparser` 1.0.6 e `resume-parser` 0.8.4 (código aberto, instalados em venv descartável) não rodam: trazem modelos do spaCy 2 e falham ao carregar no spaCy 3.8 (`E053`, config.cfg ausente). Não há parser de currículo mantido e local que sirva; o teste precisa ser feito em serviço real (envio manual do `completo.pdf`, dados fictícios).

## Teste em analisador real (1 de 2, 2026-12-21)
- **Analisador 1: Affinda Resume Parser** (imagem oficial `affinda/resume-parser`, rodada localmente em Docker, modo de avaliação, sem conta, sem envio do arquivo para fora). Documento: PDF compilado do `completo.json` (dados fictícios, Maria Exemplo Silva). Qualidade de extração informada pelo próprio parser: **0,95 (faixa "high")**, documento classificado como currículo.
- **Leu certo:** nome (nome e sobrenome separados), e-mail, telefone (com país), cidade, LinkedIn, resumo, as duas experiências (cargo, empresa, datas, descrição, tipo de vínculo), formação, certificação, idiomas e habilidades (com meses de experiência calculados).
- **Leu errado ou incompleto:** (1) o **GitHub** do cabeçalho não saiu, só o LinkedIn; (2) a **formação apareceu duas vezes**, a segunda com "Bacharelado – Sistemas de Informação, Universidade Exemplo" inteira no campo de qualificação, e o campo de área de estudo veio vazio; (3) a lista de conquistas veio com itens vazios. Pistas para o template: o GitHub quebra em duas linhas no PDF (`github.com/` e `mariaexemplo` em linhas separadas); a linha de formação concatena curso e instituição.
- **Falta o analisador 2.** Tentei o OpenResume (roda no navegador, sem conta), mas o envio de arquivo por automação não funciona nesta sessão. Para fechar: abrir https://www.open-resume.com/resume-parser, soltar `~/Downloads/typst-to-pdf/curriculo-ficticio-teste/curriculo-ficticio.pdf` e registrar o que ele leu.
- **Ajuste do template e reteste no mesmo analisador:** links numa linha própria (abaixo do contato) e formação em duas linhas (instituição e período; depois curso e área). Reteste no Affinda: qualidade 0,94 (alta); formação agora sai **uma vez**, com instituição, curso "Bacharelado" e área "Sistemas de Informação"; as conquistas vêm preenchidas. **O GitHub continua sem ser extraído** (só o LinkedIn), mesmo na linha própria e sem quebra: parece limitação do analisador com links que não são de rede profissional. Segue como achado, sem mudança de template.
