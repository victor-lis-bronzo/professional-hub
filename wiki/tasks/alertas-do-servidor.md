---
title: "Avisar por SNS sobre login, backup, memória e swap"
type: task
status: completed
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
- [x] Falhas repetidas de login geram um aviso externo, com intervalo mínimo entre avisos.
- [x] Falha do backup agendado gera um aviso.
- [x] Memória ou swap altos de forma constante geram um aviso; um pico isolado, não.
- [x] Falha ao publicar o aviso não derruba o hub nem o backup.
- [x] O aviso não leva segredo nem dado pessoal, e o endereço do tópico fica só no servidor.
- [x] Sem tópico configurado, o servidor funciona como hoje.
- [x] Ativado no servidor com o `install.sh` da tag que o contenha, com um aviso real recebido.

## Notas
- Sem agente do CloudWatch ([[2026-12-21-hospedar-em-ec2]]).
- Só passa a valer depois de rodar o `install.sh` da tag que o contenha.
- O tópico precisa existir, com a inscrição confirmada.
- Roteiro de ativação, testes à mão e limites em `docs/deploy-aws.md`, passo 10.
- Ativado em 2026-12-30 com o `install.sh` da v0.12.0. O usuário recebeu por e-mail um aviso de cada tipo: backup, login e memória, disparados pelos testes do roteiro.

### Testes (`deploy/test-alertas.sh`, em `make test-deploy`)
- Login: a linha do hub gera um aviso com a maior contagem; outro só depois de 1 hora; outras linhas `ALERTA` não contam; falha ao ler o journal não perde a janela.
- Backup: a falha gera aviso; se a publicação falhar, a verificação seguinte envia; sai mesmo sem poder gravar o estado.
- Memória e swap: avisa na terceira verificação seguida; picos isolados, limite exato e verificações espaçadas não avisam; repete só depois de 6 horas.
- Publicação com falha: sai com erro, tenta de novo e não impede os outros avisos.
- Sigilo: endereço, e-mail, token e ARN não aparecem no aviso nem na saída.
- Sem tópico: sai com 0, sem publicar nem guardar estado.
- Pacote: arquivos novos no `Makefile`, no `install.sh` e na comparação do `hub-deploy`; `OnFailure` no backup; serviços sem root.
