---
title: "Avisar por SNS sobre login, backup, memória e swap"
type: task
status: in_progress
vertical: "integracoes"
priority: medium
depends_on: ["[[deploy-24x7]]", "[[auditoria-e-logs]]"]
implements: []
github_issue: 24
related: ["[[contencao-de-dano]]", "[[2026-12-21-hospedar-em-ec2]]"]
created: 2026-12-30
updated: 2026-12-30
---

# Avisar por SNS sobre login, backup, memória e swap

## Contexto
Issue #24 e o alarme da #19. Hoje os alertas só aparecem no log do servidor.

## Critérios de aceite
- [ ] Falhas repetidas de login geram um aviso externo, com intervalo mínimo entre avisos.
- [ ] Falha do backup agendado gera um aviso.
- [ ] Memória ou swap altos de forma constante geram um aviso; um pico isolado, não.
- [ ] Falha ao publicar o aviso não derruba o hub nem o backup.
- [ ] O aviso não leva segredo nem dado pessoal, e o endereço do tópico fica só no servidor.
- [ ] Sem tópico configurado, o servidor funciona como hoje.

## Notas
- Sem agente do CloudWatch ([[2026-12-21-hospedar-em-ec2]]).
- Só passa a valer depois de rodar o `install.sh` da tag que o contenha.
- O tópico precisa existir, com a inscrição confirmada.
