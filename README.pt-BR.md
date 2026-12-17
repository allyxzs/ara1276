<p align="center"><img src="assets/demo.gif" alt="ARA 1276 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1276 logo" width="120"></p>

# ARA 1276 — Consultor de Treinamento Interno

**Diagnóstico de lacunas de habilidade com prioridades e sugestões concretas de treinamento, totalmente local.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1276/actions/workflows/ci.yml/badge.svg)

## O que faz

ARA 1276 diagnostica lacunas de habilidade (nível exigido vs. nível atual, pessoas afetadas e criticidade), ordena por pontuação de impacto e sugere o formato de treinamento adequado a cada lacuna.

- Interface trilíngue EN (padrão) / PT / ES com seletor visível e preferência salva (localStorage)
- Dashboard escuro premium com paleta e layout próprios
- CLI + API JSON local, demo offline determinística, gráfico SVG gerado pelo próprio código
- Só biblioteca padrão, zero dependências, sem rede externa, sem telemetria

## Interface

![ARA 1276](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar localmente

Go, standard library only. No external dependencies.

```bash
./bin/ara1276 demo
./bin/ara1276 diagnose exemplo/habilidades.json
./bin/ara1276 grafico assets/grafico.svg
./bin/ara1276 serve   # http://127.0.0.1:12760
make check
```

Demo output (deterministic, fictional data, reference date 2026-12-17):

```text
ARA 1276 — Internal Training Consultant (reference date 2026-12-17)
skills=5 people=102 critical_gaps=3 mean_gap=2.0
- [alert] Data privacy — level 2 → 5 (gap 3), 40 people, criticality 5; suggestion: intensive program with mentoring and practice labs (score 100.0)
- [alert] Spreadsheets — level 2 → 4 (gap 2), 26 people, criticality 4; suggestion: structured course (4-6 weeks) with applied exercises (score 34.7)
- [alert] Customer negotiation — level 1 → 4 (gap 3), 9 people, criticality 4; suggestion: intensive program with mentoring and practice labs (score 18.0)
- [warn] Project planning — level 3 → 4 (gap 1), 15 people, criticality 3; suggestion: short workshop plus peer practice sessions (score 7.5)
- [warn] Public speaking — level 2 → 3 (gap 1), 12 people, criticality 2; suggestion: short workshop plus peer practice sessions (score 4.0)
```

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1276","porta":12760}`
- `GET /api/demo` → demo result as JSON (`summary` + `items`)
- `POST /api/diagnose` with JSON like `exemplo/habilidades.json` → same result shape
- `GET /` → trilingual page (EN default, PT, ES; preference saved in localStorage)

## Testes

```bash
make check   # tests + deterministic chart diff + demo + example
```

Tests cover the core logic, the three languages (same i18n key set in EN/PT/ES, selector, EN default, localStorage) and that the three READMEs exist and link to each other.

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1:12760`, sem CDN, sem telemetria e nenhum dado sai do computador. Dados de pessoas/treinamento colados ficam no processo local.

## Limites honestos

É um organizador local baseado apenas nos dados que você fornece. Não substitui seu LMS, registros de RH, controle de conformidade ou julgamento profissional. Confira nomes, prazos e conclusões nos sistemas oficiais antes de emitir certificados ou reportar números.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
