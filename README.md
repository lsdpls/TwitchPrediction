# TwitchPredict

Локальный веб-инструмент для управления ставками (Channel Points Predictions) на Twitch. Запускается на своём компьютере, открывается в браузере — один клик запускает ставку на канале.

## Требования

- Go 1.21+
- Аккаунт стримера со статусом **Affiliate** или **Partner** (ставки доступны только им)
- Зарегистрированное приложение на [dev.twitch.tv](https://dev.twitch.tv/console)

## Регистрация Twitch-приложения (один раз)

1. [dev.twitch.tv/console](https://dev.twitch.tv/console) → **Applications** → **Register Your Application**
2. Заполнить:
   - **Name**: любое (например `TwitchPredict`)
   - **OAuth Redirect URLs**: `http://localhost:8080/auth/callback`
   - **Category**: Other
3. Сохранить **Client ID** и сгенерировать **Client Secret**

## Установка

```bash
git clone <repo>
cd TwitchPredict

# Создать .env с кредами (пример в .env.example)
cp .env.example .env
# Заполнить CLIENT_ID и CLIENT_SECRET в .env

make build
```

Бинарник появится в `build/twitchpredict`.

## Запуск

```bash
make run
# или напрямую
build/twitchpredict
```

При запуске браузер открывается автоматически. Если приложение уже запущено — второй запуск просто откроет браузер на работающий экземпляр.

## Авторизация (один раз)

1. При первом запуске открывается страница с кнопкой **Войти через Twitch**
2. Авторизоваться под **аккаунтом стримера** (не модератора — API не позволяет)
3. После редиректа обратно интерфейс готов к работе

Токены сохраняются в `build/.tokens.json` и переиспользуются при следующем запуске. Обновление токенов происходит автоматически.

## Использование

### Шаблоны
Сохранённые ставки отображаются в верхней сетке. Нажать **Запустить** — ставка мгновенно появляется на канале.

### Создание ставки вручную
Форма внизу страницы. Заполнить вопрос, длительность, варианты и нажать **Запустить**. Либо **Сохранить шаблон** для повторного использования.

### Управление активной ставкой
Появляется автоматически (опрос каждые 5 секунд):
- **Стоп-приём** — прекратить приём ставок, итог ещё не подведён
- **Исход: [вариант]** — завершить ставку с подтверждением, поинты распределяются
- **Отменить** — отменить ставку с подтверждением, все поинты возвращаются

### Завершение приложения
Кнопка **завершить приложение** в правом углу хедера.

## Лимиты Twitch API

| Поле | Ограничение |
|------|-------------|
| Вопрос ставки | макс. 45 символов |
| Вариант исхода | макс. 25 символов |
| Количество вариантов | от 2 до 10 |
| Длительность | 1–1800 секунд (1–30 минут) |
| Одновременно активных ставок | 1 |

Все ограничения проверяются на сервере перед отправкой в Twitch API.

## Структура проекта

```
TwitchPredict/
├── .env                  # Креды (CLIENT_ID, CLIENT_SECRET) — в git не попадают
├── .env.example          # Шаблон .env
├── .gitignore
├── Makefile
├── go.mod / go.sum
├── main.go               # Точка входа, загрузка конфига
├── internal/
│   ├── auth/
│   │   └── auth.go       # Хранение OAuth-токенов в .tokens.json
│   ├── twitch/
│   │   └── client.go     # Обёртка над Twitch Helix API
│   └── server/
│       └── server.go     # HTTP-роуты + HTML-интерфейс
└── build/                # Папка сборки (в git не попадает)
    ├── twitchpredict          # Бинарник macOS
    ├── twitchpredict.exe      # Бинарник Windows x64
    ├── twitchpredict-arm64.exe # Бинарник Windows ARM64
    ├── .tokens.json           # OAuth-токены (создаётся при первом входе)
    └── templates.json         # Сохранённые шаблоны (создаётся при первом сохранении)
```

## Конфигурация (опционально)

Файл `config.yaml` рядом с бинарником (в `build/`). Если файла нет — используются дефолты.

```yaml
port: 8080
redirect_uri: "http://localhost:8080/auth/callback"
```

## Makefile

| Команда | Действие |
|---------|----------|
| `make build` | Собрать бинарник для macOS в `build/` |
| `make build-win` | Собрать `.exe` для Windows x64 в `build/` |
| `make build-win-arm` | Собрать `.exe` для Windows ARM64 в `build/` |
| `make run` | Собрать и запустить (macOS) |
| `make clean` | Удалить `build/` |

## Twitch API

Используется [Helix API](https://dev.twitch.tv/docs/api/reference/) через библиотеку [nicklaw5/helix](https://github.com/nicklaw5/helix).

| Операция | Endpoint | Scope |
|----------|----------|-------|
| Авторизация | `GET id.twitch.tv/oauth2/authorize` | `channel:manage:predictions` |
| Получить текущего пользователя | `GET /helix/users` | — |
| Создать ставку | `POST /helix/predictions` | `channel:manage:predictions` |
| Получить ставки | `GET /helix/predictions` | `channel:manage:predictions` |
| Завершить/отменить/заблокировать | `PATCH /helix/predictions` | `channel:manage:predictions` |
| Статус стрима | `GET /helix/streams` | — |
