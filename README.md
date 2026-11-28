# VIP Cargo Discord Go

Bot de cargos VIP para Discord em **Go**, integrado ao Mercado Pago Checkout Pro.

## Recursos da primeira versão
- Comando slash `/vip painel` publica a vitrine de planos.
- `/vip descricao texto:<descrição>` salva a descrição personalizada (admin).
- Planos mensal, trimestral, anual e vitalício com os preços iniciais combinados.
- Botões de compra geram link do Checkout Pro (Pix, cartão e outros métodos habilitados na conta).
- Polling consulta pagamentos pendentes e libera cargo somente quando encontra pagamento aprovado.
- SQLite guarda configurações, pagamentos e validade dos VIPs.
- Worker remove o cargo temporário quando expira.

## Configuração
1. Copie `.env.example` para `.env` e preencha os tokens e IDs.
2. Defina `VIP_CHANNEL_ID` para o canal da vitrine, `VIP_ROLE_ID` para o cargo e `DISCORD_GUILD_ID` para o servidor.
3. Convide o bot com **Manage Roles**, **Send Messages**, **Embed Links** e **Use Application Commands**. O cargo do bot precisa ficar acima do cargo VIP.
4. Execute:

```sh
go mod tidy
go run .
```

## Variáveis
- `DISCORD_TOKEN`: token do bot.
- `DISCORD_GUILD_ID`: ID do servidor para registrar comandos (pode ficar vazio para comandos globais).
- `DISCORD_ADMIN_ROLE_ID`: cargo administrativo permitido.
- `MP_ACCESS_TOKEN`: Access Token do Mercado Pago.
- `VIP_ROLE_ID`: ID do cargo VIP.
- `VIP_CHANNEL_ID`: canal onde o painel será publicado.
- `DATABASE_PATH`: arquivo SQLite.
- `POLL_INTERVAL`: intervalo do polling (padrão 10s).
- `PAYMENT_TIMEOUT`: reservado para timeout de pagamento.

## Limitações atuais
Esta é uma base inicial funcional, não uma versão final auditada. O painel publica uma nova mensagem ao usar o comando; edição da mensagem existente, alteração de nome/preço/descrição individual dos planos, upload de banner e tela de configuração por modal ainda não foram implementados. O fluxo de pagamentos deve ser testado em credenciais de teste do Mercado Pago antes de produção. O polling usa busca por referência externa e precisa ser validado com pagamentos reais/de teste na conta configurada.

Nunca publique tokens ou credenciais no repositório.
