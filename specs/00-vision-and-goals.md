# 00 — Visão, objetivos e métricas

## 1. Problema

Quem ensina (professor, líder de célula, RH, treinador) precisa de engajamento rápido e mensurável.
As ferramentas populares (Kahoot, Quizizz, Mentimeter) são SaaS com preço por assento, dados em
terceiros, limites de participantes no plano gratuito e dependência de internet externa. Instituições
com restrição de dados (escolas, igrejas, órgãos públicos) não podem ou não querem mandar nomes de
alunos para fora.

## 2. Proposta

**quaquaquiz** entrega o essencial de uma plataforma de quiz em um pacote que você hospeda:

- **Criar** quiz com perguntas de múltipla escolha (com imagem), tempo e pontos por pergunta.
- **Rodar ao vivo:** o host abre uma sala com **PIN de 6 dígitos**, os participantes entram pelo
  celular (só apelido, sem conta), cada pergunta tem contagem regressiva e pontos por acerto +
  velocidade, placar parcial entre perguntas e pódio final.
- **Rodar assíncrono:** link compartilhável, o participante responde no seu ritmo, resultados ficam
  registrados.
- **Medir:** relatório por sessão (participantes, acertos por pergunta, distribuição de respostas,
  tempo médio) e **exportação CSV**.

## 3. Princípios de produto

| ID | Princípio | Consequência prática |
|---|---|---|
| P-01 | **Entrar em 10 segundos** | Participante só digita PIN + apelido. Sem cadastro, sem app, sem e-mail. |
| P-02 | **O host nunca fica no escuro** | Toda ação do host dá feedback imediato (quantos conectados, quantos responderam). |
| P-03 | **Celular-first para o jogador, desktop-first para o host** | Duas UIs distintas de verdade, não uma responsiva genérica. |
| P-04 | **Resiliente a rede ruim** | Reconexão preserva apelido, score e resposta já enviada. Nunca "perder" jogador por oscilação. |
| P-05 | **Dados ficam em casa** | Operação 100% self-hosted, sem telemetria, sem chamada externa obrigatória. |
| P-06 | **Honesto e justo** | Servidor decide tempo e pontos; gabarito não vaza antes da hora; desempate explícito. |
| P-07 | **Diversão acima de features** | Se um recurso atrapalha o fluxo ao vivo (ex.: modais bloqueantes), ele não entra. |

## 4. Públicos (personas)

| Persona | Papel no sistema | Necessidade principal |
|---|---|---|
| **Professor / líder** | `host` | Montar um quiz rápido, rodar em sala com 30–50 pessoas, ver quem acertou o quê |
| **Participante** | anônimo em sala / `player` com conta no assíncrono | Entrar rápido, ver se acertou, não travar |
| **Coordenador / admin** | `admin` | Criar contas de hosts, ver histórico, exportar dados |
| **TI / quem instala** | operador | Subir em 10 minutos com Docker Compose, backup simples |

## 5. Métricas de sucesso (como saberemos que funcionou)

Metas para as primeiras 4 semanas de uso real em uma instituição:

| Métrica | Alvo |
|---|---|
| Tempo do host: "quiz pronto" → "sala no ar" | < 60 s |
| Tempo do participante: abrir link → estar no lobby | < 15 s |
| Taxa de jogadores que conseguem responder a 1ª pergunta | ≥ 97% |
| Latência p95 do evento `question_started` (servidor → cliente) | < 250 ms em LAN |
| Sessões ao vivo com ≥ 20 participantes | ≥ 10 por mês |
| Perda de score por reconexão | 0 casos |

## 6. Não-objetivos (explícitos)

- Não competir em catálogo de conteúdo: não haverá marketplace de quizzes públicos.
- Não ser LMS: sem turmas, notas, boletim, integração com Moodle (fica no backlog).
- Não ser plataforma de videoconferência: o host projeta a própria tela.
- Não ser multi-tenant: **uma instância = uma instituição**. Isolamento entre instituições não é
  um requisito do MVP e simplifica muito o modelo de dados.
- Não monetizar: sem planos, limites de plano, faturamento.

## 7. Riscos de produto e mitigação

| Risco | Mitigação no MVP |
|---|---|
| WiFi da sala cai no meio | WS com reconexão + estado recuperável (`specs/06` §6) |
| Alguém entra na sala e atrapalha (troll) | Host pode expulsar participante; apelido limitado a 20 chars; sem chat livre |
| Participante cola do vizinho | Ordem das alternativas embaralhada por padrão; janela de tempo curta |
| Host clica errado e "passa" a pergunta | Host pode fechar a pergunta manualmente e seguir; ação é confirmada |
| Instituição não tem quem administre | Admin pode ser criado por variável de ambiente no primeiro boot |
