# PlugaWAPI

API de WhatsApp em Go (baseada em whatsmeow), open-source, com suporte a mensagens, grupos, contatos, chamadas de voz 1:1, webhooks, IA e muito mais.

> **Nota:** A PlugaWAPI é uma API **completa** de WhatsApp que suporta **mensagens de texto/mídia**, grupos, contatos, webhooks **e** chamadas de voz 1:1. Não é apenas VoIP.

## Funcionalidades

- Sessões multi-conta (QR code e código de pareamento)
- Envio/recebimento de mensagens (texto, imagem, áudio, vídeo, documento, localização)
- Histórico local (SQLite ou PostgreSQL)
- Contatos, grupos, reações, presença, newsletter
- Mensagens interativas (botões, listas, carrossel)
- Chamadas de voz 1:1 (WebRTC via pion, codec MLow)
- Hold/Resume/Mute, gravação WAV, transcrição + análise por IA (Whisper)
- Webhooks com retry
- Auto-reconexão
- API Tester e documentação embutidos
- Painel web React

## Build

```bash
cd plugawapi-base
go build -o plugawapi ./cmd/server
cd client && npm install && npm run build
```

## Run

```bash
./plugawapi -addr :8080 -db plugawapi.db -static client/dist
```

Com PostgreSQL:
```bash
DATABASE_URL=postgres://user:pass@host:5432/db ./plugawapi -addr :8080 -static client/dist
```

Com Redis:
```bash
REDIS_URL=redis://localhost:6379 ./plugawapi -addr :8080 -static client/dist
```

## Variáveis de ambiente

| Variável | Descrição |
|---|---|
| `DATABASE_URL` | PostgreSQL (opcional, fallback SQLite) |
| `REDIS_URL` | Redis para cache/DLQ (opcional) |
| `PLUGAWAPI_WEBHOOK_URL` | URL do webhook para eventos |
| `OPENAI_API_KEY` | Para transcrição/IA |
| `AI_BASE_URL` | Base URL do LLM (default OpenAI) |
| `AI_MODEL` | Modelo (default gpt-4o-mini) |
| `AI_PROMPT` | Prompt de análise |

## Documentação

Acesse `/docs` no painel para a lista completa de endpoints.

## Licença

MIT (base WaCalls) + código próprio. 
