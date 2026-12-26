# Contrato dos dados do currículo (template v1)

Envie **apenas dados em JSON**; o hub guarda o JSON e a versão do template, e o PDF é
compilado no navegador do usuário. Não escreva Typst e não gere PDF.

## Obrigatórios (BR-014)
- `name`: nome completo.
- `email`: e-mail válido.
- Ao menos uma entrada em `experience` (com `role` ou `company`) **ou** em `education` (com `institution` ou `degree`).

Se faltar algo, o hub recusa listando o que falta. **Pergunte ao usuário. Nunca invente** nem preencha com texto de enchimento (BR-015).

## Opcionais
| Campo | Tipo | Observação |
|---|---|---|
| `lang` | `"pt"` ou `"en"` | idioma do currículo, conforme o anúncio da vaga: envie sempre (sem ele, `pt`). Muda os títulos das seções; os textos você escreve no mesmo idioma |
| `phone`, `location` | texto | |
| `links` | `[{label, url}]` | só o `url` aparece |
| `summary` | texto | resumo profissional |
| `experience` | `[{role, company, location, start, end, current, bullets[]}]` | `current: true` mostra "Presente"; `bullets` são as realizações |
| `projects` | `[{name, url, start, end, current, description, bullets[]}]` | projetos que comprovam o que a vaga pede (1 a 3); sem `name`, não aparece; `url` só se for público |
| `education` | `[{institution, degree, field, location, start, end, details}]` | |
| `skills` | `[{category, items[]}]` | |
| `certifications` | `[{name, issuer, date}]` | |
| `languages` | `[{name, level}]` | |

## Valores vazios
Texto vazio, só espaços, `null`, `"N/A"` e `"-"` valem como **ausente**. Campo ausente some com o
rótulo; seção sem conteúdo some com o título (BR-016). Datas são texto livre (ex.: `"Jan 2022"`).

## Uma página
O currículo deve caber em **1 página A4**. O navegador compila, conta as páginas e, se passar de 1, repete com
passos de compactação (fonte 10,5 → 10 → 9,5 pt, margens e espaçamentos menores) até o piso de 9,5 pt; o passo
vai no campo interno `_fit` (0 a 3), que o navegador injeta ao compilar e que **não faz parte dos seus dados**: não o envie.
Se no piso ainda passar de 1 página, a interface avisa ("o currículo tem N páginas; reduza o conteúdo"). Por isso,
escreva enxuto: escolha as experiências e realizações mais relevantes para a vaga em vez de listar tudo. O período
do cargo (ex.: "mar/2025 – Presente") nunca quebra de linha; cargo longo quebra antes dele.

## Regras de triagem automática (ATS) (BR-018)
- Coluna única, fonte padrão, texto real (sem imagens, tabelas ou ícones).
- Seções com nomes convencionais: Resumo Profissional, Experiência Profissional, Projetos, Formação Acadêmica, Habilidades, Certificações, Idiomas (em inglês: Professional Summary, Work Experience, Projects, Education, Skills, Certifications, Languages).
- Use só fatos do dossiê do usuário (o perfil no hub, com `ler_perfil`) e respeite as regras de publicação dele (BR-017).

## Exemplo de formação e datas
- `degree` é o grau ou curso ("Bacharelado", "Técnico em Informática") e `field` é a área ("Sistemas de Informação"); o template mostra os dois juntos ("Bacharelado – Sistemas de Informação").
- `start` e `end` são texto livre ("jan/2022", "2021"). Para o cargo atual use `"current": true` em vez de `end`.
