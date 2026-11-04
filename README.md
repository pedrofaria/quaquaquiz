# quaquaquiz

Plataforma de quiz **all-in-one**, single-tenant e self-hosted. O quiz é um arquivo
`*.qqq.yaml`; o resultado é um `.md` em `results/`; a partida vive na memória do processo.
**Um único binário** — copiar o arquivo é a instalação inteira.

> Este repositório é **spec-driven**: a implementação é feita por um agente de IA seguindo
> [`AGENTS.md`](./AGENTS.md) e a especificação em [`specs/`](./specs/INDEX.md).
> Comece por `AGENTS.md`.

## Status

✅ **v0.1.0 jogável**: painel do apresentador, lobby ao vivo, perguntas com tempo, placar
parcial/final e arquivo de resultado. Veja [`specs/PROGRESS.md`](./specs/PROGRESS.md).

## Instalar e rodar

```bash
make build            # gera bin/quaquaquiz (frontend embutido)
./bin/quaquaquiz      # porta 80 → 8000..8999 se estiver ocupada
```

Na primeira execução o servidor cria um `exemplo.qqq.yaml` ao lado do binário e imprime no
terminal o link do painel — **o token muda a cada boot** e é a única credencial:

```
  Painel:  http://192.168.0.12:8000/admin?token=AbC...xyz
  Jogador: http://192.168.0.12:8000
```

1. abra o **Painel** e clique em *Administrar* no quiz;
2. **Habilitar** libera o código de 4 dígitos e o QR;
3. os jogadores entram em `/`, digitam o código (ou abrem o link `/q/1234`);
4. **Iniciar partida** — cada pergunta mostra o tempo; *Próxima pergunta* avança;
5. **Encerrar e gravar resultado** escreve `results/<quiz>.qqq.YYYYMMDD-HHIISS.md`.

Flags: `-p 8080` / `--port=8080` desliga a escolha automática de porta.

## O arquivo do quiz

```yaml
name: Capitais do mundo
config:
  randomizeQuestions: false
  randomizeChoices: true
  showLeaderboard: true
  allowLateJoin: false
  speedScoring: true
  questionTime: 20s
  lockOnFirstTap: false
questions:
  - prompt: Qual é a capital da França?
    correct: 0
    choices: [Paris, Londres, Berlim, Madrid]
```

Formato completo e validações: [`specs/18-quiz-yaml-format.md`](./specs/18-quiz-yaml-format.md).

## Desenvolvimento

| Comando | Efeito |
|---|---|
| `make dev` | Vite (`:5173`, proxy `/api` e `/ws`) + `go run ./cmd/qq` |
| `make build` | frontend → `web/dist`, depois `go build -o bin/quaquaquiz ./cmd/qq` |
| `make verify` | lint → typecheck → test → build (o portão) |
| `make test-e2e` | Playwright contra o binário real (desktop + viewport de celular) |

## Documentos

- [`AGENTS.md`](./AGENTS.md) — contrato de execução para o agente implementador
- [`specs/INDEX.md`](./specs/INDEX.md) — índice da especificação
- [`specs/13-roadmap.md`](./specs/13-roadmap.md) · [`specs/PROGRESS.md`](./specs/PROGRESS.md)

Licença: a definir (`specs/14-decisions-adr.md`, ADR-0001).
