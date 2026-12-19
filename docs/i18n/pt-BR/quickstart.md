# 9RouterX Início Rápido (Português do Brasil)

Este guia complementa o [README em português](./README.md). Para a documentação completa, consulte o README em inglês e a [wiki](https://yanstd888.github.io/9routerx/).

## Requisitos

- **Executar o binário:** Node.js não é necessário (um único binário Go).
- **Compilar do código-fonte:** Go 1.27 e Bun 1.x (o painel é embutido no binário, então compile o web primeiro) e depois `make build`.
- **Node.js >= 18:** apenas para instalar o wrapper npm.

## Porta e banco de dados

- Porta padrão: `20128`.
- Banco SQLite: `DATA_DIR/db/data.sqlite`.
- Compatível como substituto direto do 9Router / 9router-go: `providers`, conexões OAuth, combos, chaves de API de clientes e histórico de uso continuam funcionando sem migração.

| Modo | `DATA_DIR` padrão |
| :--- | :--- |
| Linux / macOS | `~/.9router` |
| Windows | `%APPDATA%\9router` |
| Docker | monte `~/.9router:/data` e use `-e DATA_DIR=/data` |

> **Aviso:** não execute 9Router e 9RouterX ao mesmo tempo sobre o mesmo arquivo SQLite. Pare o processo antigo primeiro para que apenas um binário mantenha o bloqueio de escrita.

## Primeiros passos

1. Instale: `npm install -g 9routerx` (ou baixe o binário nas Releases).
2. Inicie: `9routerx`.
3. Abra `http://localhost:20128`, entre com `123456` e altere a senha.
4. Crie uma chave de API: **Settings → API Keys → Create Key**.
5. Adicione conexões de provedores em **Providers**.
6. (Opcional) Crie um **Combo** para failover em várias camadas.

## Modelos gratuitos para testar agora

Sem chave paga, teste com modelos gratuitos como `oc/big-pickle` (OpenCode Free). Alguns modelos exigem login OAuth uma única vez (por exemplo, `antigravity/gemini-3.7-flash-medium` via Google).

## Solução de problemas

- **401 Authentication required:** ainda não há chave de API do gateway — crie uma em **Settings → API Keys**.
- **Gateway não responde:** verifique se a porta `20128` não está em uso por outro processo.
- **Cota esgotada:** o 9RouterX faz fallback automático para modelos mais baratos/gratuitos ao usar combos.
