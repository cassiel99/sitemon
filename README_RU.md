# sitemon

> [English](README.md) | [Русский](README_RU.md)

Быстрый CLI-инструмент для мониторинга доступности сайтов и времени их ответа.

## Возможности

- **Параллельные проверки** — все цели проверяются одновременно через goroutines
- **Непрерывный мониторинг** — запускается по таймеру, перечитывает конфиг на каждом тике
- **История и статистика** — uptime в процентах и среднее время ответа по каждой цели
- **Slack-уведомления** — отправляет сообщение когда сайт падает
- **Конфиг через Viper** — YAML-файл + переопределение через переменные окружения
- **Удобен для скриптов** — команда `check` завершается с кодом `1` если цель недоступна
- **Кросс-платформенный** — один статический бинарник, без CGO

## Установка

### Из GitHub Releases

Скачай бинарник для своей ОС со страницы [Releases](../../releases) и добавь его в `$PATH`.

### Из исходников

```bash
go install github.com/cassiel99/sitemon@latest
```

### Сборка вручную

```bash
git clone https://github.com/cassiel99/sitemon.git
cd sitemon
go build -o sitemon .
```

## Быстрый старт

```bash
# Разовая проверка
sitemon check https://example.com

# Добавить цели в конфиг
sitemon add https://example.com --name "Мой сайт"
sitemon add https://api.example.com/health --status 200 --name "API"

# Посмотреть список целей
sitemon list

# Запустить непрерывный мониторинг (остановить — Ctrl+C)
sitemon watch

# Показать статистику uptime
sitemon report

# Удалить цель
sitemon remove https://example.com
```

## Конфигурация

Скопируй пример конфига и отредактируй:

```bash
mkdir -p ~/.sitemon
cp config.example.yaml ~/.sitemon/config.yaml
```

По умолчанию конфиг лежит в `~/.sitemon/config.yaml`. Переопределить путь: `--config <путь>`.

```yaml
# Интервал проверок для команды 'watch'
interval: 30s

# Таймаут одного HTTP-запроса
timeout: 10s

targets:
  - url: https://example.com
    name: Мой сайт
    expected_status: 200   # 200 — значение по умолчанию

  - url: https://api.example.com/health
    name: API
    expected_status: 200

notifications:
  # Вставь сюда URL Slack Incoming Webhook для алертов при падении
  slack_webhook: ""

storage:
  # Где хранить историю проверок
  path: ~/.sitemon/history.json
```

### Переменные окружения

Любой параметр конфига можно переопределить переменной окружения с префиксом `SITEMON_`:

```bash
SITEMON_INTERVAL=60s sitemon watch
SITEMON_TIMEOUT=5s sitemon check https://example.com
```

## Команды

| Команда | Описание |
|---|---|
| `check <url> [url...]` | Разовая проверка одного или нескольких URL |
| `watch` | Непрерывный мониторинг всех целей из конфига |
| `add <url>` | Добавить URL в конфиг |
| `remove <url>` | Удалить URL из конфига |
| `list` | Показать все настроенные цели |
| `report` | Показать статистику uptime и времени ответа |

### Флаги команды `check`

| Флаг | По умолчанию | Описание |
|---|---|---|
| `--timeout, -t` | `10` | Таймаут запроса в секундах |
| `--status, -s` | `200` | Ожидаемый HTTP-статус |

### Флаги команды `add`

| Флаг | Описание |
|---|---|
| `--name, -n` | Человекочитаемое имя цели |
| `--status, -s` | Ожидаемый HTTP-статус (по умолчанию 200) |

### Флаги команды `watch`

| Флаг | Описание |
|---|---|
| `--interval, -i` | Интервал проверок в секундах (переопределяет конфиг) |

### Глобальные флаги

| Флаг | Описание |
|---|---|
| `--config` | Путь к файлу конфига |
| `--version` | Версия бинарника |

## Публикация релиза

Поставь тег и запушь — GitHub Actions автоматически соберёт бинарники для Linux, macOS и Windows:

```bash
git tag v1.0.0
git push origin v1.0.0
```

Бинарники появятся на странице Releases вместе с контрольными суммами.

## Технологии

- [Cobra](https://github.com/spf13/cobra) — фреймворк для CLI
- [Viper](https://github.com/spf13/viper) — управление конфигурацией
- [color](https://github.com/fatih/color) — цвета в терминале
- [tablewriter](https://github.com/olekukonko/tablewriter) — вывод таблиц
