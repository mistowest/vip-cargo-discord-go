# VIP Cargo Discord Go

Bot simples para venda e gerenciamento de cargos VIP no Discord com Mercado Pago Checkout Pro.

## Stack
- Go + DiscordGo
- Mercado Pago Checkout Pro (Pix, cartão e meios habilitados na conta)
- SQLite
- Polling de pagamentos (sem webhook)

## Configuração
1. Copie `.env.example` para `.env` e preencha os tokens/IDs.
2. No Discord Developer Portal, habilite **Message Content Intent** apenas se adicionar funcionalidades que precisem dele. O bot usa comandos slash e componentes.
3. Convide o bot com permissões **Manage Roles**, **Send Messages**, **Embed Links** e **Use Application Commands**. O cargo do bot precisa ficar acima do cargo VIP.
4. Execute:

```sh
go mod tidy
go run .
```

## Painel
O comando `/vip painel` publica a vitrine no canal configurado por `VIP_CHANNEL_ID`. O texto inicial pode ser alterado no painel administrativo por comandos futuros; a configuração do painel é persistida no SQLite.

## Pagamentos
O bot cria uma preferência do Checkout Pro via API do Mercado Pago e verifica o pagamento a cada intervalo configurado. O cargo só é concedido após status `approved`. Nunca coloque o Access Token em mensagens ou no repositório.

## Estado atual
Base inicial: conexão Discord, comandos slash, SQLite e criação de preferência Checkout Pro. O fluxo de polling e gerenciamento completo de expiração/edição do painel serão completados nas próximas etapas.
