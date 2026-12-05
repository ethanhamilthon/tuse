# just enter `tuse` in your terminal

Когда ты выбераешь себе кодинг агента, есть 2 варианта: bloated ones (claude code, omp, hermes) or super configurable ones (pi, dsh, opencode). Второе звучит круто, пока ты твои конфиги не превратиться на еще одну кодовую базу которого надо поддерживать.

Tuse - третий вариант. Single TOML config, no bloat, no plugins, any provider, any model, 0 system prompt.
Написан на Go, супер быстрый и легкий. Имеет все что нужно для кодинга и легко можно настроит под проект.

## Quickstart

0. Если ты хочешь использовать свои подписки (Codex, Claude, Kimi), скачай EasyCliProxyAPI (десктоп) или CliproxyAPI CLI. Скажешь спасибо потом.
1. Установи Tuse через этот скрипт (MacOS/Linux arm64/amd64):

2. Добавь свой провайдер в `~/.config/tuse.toml`
```toml
[providers.main]
base = ""
key = ""
proto = "responses"
```

3. Запускай `tuse` в терминале и начни промптить свои идеи

## Docs

- [Tuse overview](internal/agent/docs/main.md)
- [Config reference](internal/agent/docs/config.md): every option of `tuse.toml`, including hooks and their `TUSE_*` variables
- [CLI and TUI](internal/agent/docs/cli.md): flags, commands, keys

The agent reads the same files from its JavaScript tool as `docs.main`, `docs.config` and `docs.cli`, so you can just ask it to configure Tuse.

Build without a C compiler: `CGO_ENABLED=0 go build`.
