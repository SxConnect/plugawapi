# PlugaWAPI V2.0 — PostgreSQL + Redis + Painel Web Completo

## Branch
`v2` (baseada em `main` V1.0)

## Objetivos
1. Migrar armazenamento de SQLite para PostgreSQL (multi-tenant, alta escala).
2. Adicionar Redis para cache de sessões, filas de webhook (DLQ) e rate limiting.
3. Expandir o painel web React para gestão completa (mensagens, grupos, contatos, chamadas, catálogo, configurações, docs, API tester).

## Tarefas

### PostgreSQL
- [ ] Adicionar driver pgx
- [ ] Criar schema PostgreSQL (sessions, messages, contacts, groups, etc.)
- [ ] Migrar openDB para suportar DATABASE_URL (fallback SQLite)
- [ ] Migrar queries (PostgreSQL syntax)
- [ ] Testes de integração com PostgreSQL

### Redis
- [ ] Adicionar cliente go-redis
- [ ] Cache de sessões
- [ ] Fila de webhooks (DLQ) com retry
- [ ] Rate limiting por IP/instância

### Painel Web Completo
- [ ] Rotas: mensagens, grupos, contatos, chamadas, catálogo, configurações
- [ ] Stores (Zustand) para cada domínio
- [ ] Componentes de gestão
- [ ] API Tester (já implementado)
- [ ] Documentação embutida (já implementado)

## Compatibilidade
- V1.0 (main) permanece estável com SQLite.
- V2.0 (v2) é a versão de escala.
## Progresso
- openDB suporta DATABASE_URL (fallback SQLite) ✓
- Schema PostgreSQL: pendente (placeholders ? precisam de $1)
- Redis cache + DLQ worker ✓
