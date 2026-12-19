# Guía Rápida de 9RouterX (Español)

Esta guía complementa el [README en español](./README.md). Para la documentación completa, consulta el README en inglés y la [wiki](https://yanstd888.github.io/9routerx/).

## Requisitos

- **Binario:** no necesita Node.js en tiempo de ejecución (un único binario Go).
- **Compilar desde el código fuente:** Go 1.27 y Bun 1.x (el dashboard se incrusta en el binario, así que primero compila la web), luego `make build`.
- **Node.js >= 18:** solo es necesario para instalar el wrapper de npm.

## Puerto y Base de Datos

- Puerto predeterminado: `20128`.
- Base de datos SQLite: `DATA_DIR/db/data.sqlite`.
- Compatible drop-in con 9Router / 9router-go: los datos de `providers`, conexiones OAuth, combos, claves API de cliente y el historial de uso se conservan sin migración.

| Modo | `DATA_DIR` predeterminado |
| :--- | :--- |
| Linux / macOS | `~/.9router` |
| Windows | `%APPDATA%\9router` |
| Docker | monta `~/.9router:/data` con `-e DATA_DIR=/data` |

> **Advertencia:** no ejecutes 9Router y 9RouterX al mismo tiempo sobre el mismo archivo SQLite. Detén primero el proceso antiguo para que solo un binario tenga el bloqueo de escritura de SQLite.

## Primeros Pasos

1. Instala: `npm install -g 9routerx` (o descarga el binario desde Releases).
2. Ejecuta: `9routerx`.
3. Abre `http://localhost:20128`, inicia sesión con `123456` y cambia la contraseña.
4. Crea una clave API: **Settings → API Keys → Create Key**.
5. Añade conexiones de proveedores en **Providers**.
6. (Opcional) Crea un **Combo** para failover en niveles.

## Modelos Gratuitos para Probar Rápido

Sin claves de pago, puedes probar de inmediato con modelos gratuitos como `oc/big-pickle` (OpenCode Free). Algunos modelos requieren un inicio de sesión OAuth único (p. ej. `antigravity/gemini-3.7-flash-medium` mediante Google).

## Solución de Problemas

- **401 Authentication required:** aún no hay ninguna clave API del gateway — crea una en **Settings → API Keys**.
- **El gateway no responde:** asegúrate de que el puerto `20128` no esté en uso por otro proceso.
- **Cuota agotada:** 9RouterX baja automáticamente a un modelo económico/gratuito si usas un combo.
