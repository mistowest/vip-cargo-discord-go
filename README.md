# VIP Cargo Discord Go

Bot de venda e renovação de cargos VIP para Discord em Go, com Mercado Pago Checkout Pro e SQLite.

## Funcionalidades
- Painel VIP persistente: o comando atualiza a mensagem existente em vez de publicar duplicatas.
- Configuração pelo Discord: canal, título, descrição, banner e nome/descrição/preço de cada plano.
- Checkout Pro individual por compra, com referência externa única e chave de idempotência.
- Polling de pagamentos: valida status aprovado, referência, moeda BRL e valor esperado antes de conceder cargo.
- Entrega do cargo com tentativas automáticas caso o Discord esteja temporariamente indisponível.
- DM de confirmação após a entrega do cargo.
- Cada plano concede um cargo Discord próprio; o mesmo usuário pode ter vários VIPs simultaneamente.
- Planos acumulativos: comprar trimestral enquanto o mensal está ativo concede também o cargo trimestral; cada cargo tem sua própria validade.\n- Renovação soma o prazo vigente do mesmo plano. Ao expirar um plano, o bot remove apenas o cargo daquele plano, mantendo os outros cargos VIP ativos.
- Remoção automática de cargos expirados e timeout de pagamentos pendentes.
- SQLite persistente; sem webhook, painel web ou serviços adicionais.

## Planos iniciais
| Plano | Duração | Promocional | Original |
|---|---:|---:|---:|
| Mensal | 30 dias | R$ 5,99 | R$ 10,20 |
| Trimestral | 90 dias | R$ 22,99 | R$ 39,70 |
| Anual | 365 dias | R$ 49,99 | R$ 79,90 |

Os preços e a duração são editáveis pelo comando `/vip plano`. Todos os planos são temporários; não existe plano vitalício.

## Configuração
1. Copie `.env.example` para `.env`.
2. Preencha `DISCORD_TOKEN`, `DISCORD_GUILD_ID`, `DISCORD_ADMIN_ROLE_ID`, `MP_ACCESS_TOKEN`, os três IDs de cargo VIP (`VIP_ROLE_MONTHLY_ID`, `VIP_ROLE_QUARTERLY_ID`, `VIP_ROLE_ANNUAL_ID`) e `VIP_CHANNEL_ID`.
3. Dê ao bot as permissões **Manage Roles**, **Send Messages**, **Embed Links** e **Use Application Commands**. Coloque o cargo do bot acima de todos os cargos VIP. Configure um cargo diferente para cada plano.
4. Inicie com Docker Compose:

```sh
docker compose up -d --build
docker compose logs -f
```

Ou localmente:

```sh
go mod tidy
go run .
```

## Comandos
- `/vip painel`: publica ou atualiza a vitrine (admin).
- `/vip descricao texto:<texto>`: descrição principal.
- `/vip titulo texto:<texto>`: título.
- `/vip canal canal:<canal>`: canal da vitrine.
- `/vip imagem url:<https-url>`: banner.
- `/vip plano`: editar nome, descrição, preços e duração em dias.
- `/vip status`: consultar seus VIPs ativos.

Depois de alterar qualquer configuração, execute `/vip painel` para atualizar a vitrine.

## Variáveis de ambiente
- `DISCORD_TOKEN`: token do bot.
- `DISCORD_GUILD_ID`: servidor para registro imediato dos comandos slash.
- `DISCORD_ADMIN_ROLE_ID`: cargo administrativo opcional.
- `MP_ACCESS_TOKEN`: Access Token do Mercado Pago.
- `VIP_ROLE_MONTHLY_ID`: cargo do plano mensal.
- `VIP_ROLE_QUARTERLY_ID`: cargo do plano trimestral.
- `VIP_ROLE_ANNUAL_ID`: cargo do plano anual.
- `VIP_CHANNEL_ID`: canal inicial do painel.
- `DATABASE_PATH`: arquivo SQLite (padrão `./data/vip.db`).
- `POLL_INTERVAL`: intervalo de consulta (padrão 10s).
- `PAYMENT_TIMEOUT`: prazo máximo de pagamento pendente (padrão 30m).

## Segurança
- Nunca publique `.env` ou Access Token.
- Teste primeiro com credenciais de teste do Mercado Pago.
- A busca de pagamentos é feita pela referência única da compra; o bot não confia apenas no link ou em mensagem do usuário.
- Configure os preços e os cargos antes de divulgar o painel.
