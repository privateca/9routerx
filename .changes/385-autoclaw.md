### AutoClaw OAuth provider

Adds `autoclaw` (alias `au`), the Z.ai GLM lane that speaks AutoClaw's native
desktop protocol. The provider ships with its OAuth exchange and loopback
callback listener, lazy refresh-token rotation persisted back to the sealed
connection, the streaming executor, model capabilities, dashboard captcha
flow, and registry entries. It stays inactive until the owner connects a Z.ai
account.
