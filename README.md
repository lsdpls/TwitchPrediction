# TwitchPredict

Нативное десктопное приложение для управления ставками (Channel Points Predictions) на Twitch. Собирается под macOS и Windows, работает без браузера — один клик запускает ставку на канале.

Построено на [Wails](https://wails.io/) (Go + встроенный WebView).

## Требования

- Go 1.26+
- [Wails CLI](https://wails.io/docs/gettingstarted/installation) v2
- Аккаунт стримера со статусом **Affiliate** или **Partner** (ставки доступны только им)
- Зарегистрированное приложение на [dev.twitch.tv](https://dev.twitch.tv/console)

## Регистрация Twitch-приложения (один раз)

1. [dev.twitch.tv/console](https://dev.twitch.tv/console) → **Applications** → **Register Your Application**
2. Заполнить:
   - **Name**: любое (например `TwitchPredict`)
   - **Client Type**: **Public**
   - **Category**: Other
3. Сохранить **Client ID**

> Redirect URL и Client Secret не нужны — приложение использует [Device Code Grant](https://dev.twitch.tv/docs/authentication/getting-tokens-oauth/#device-code-grant-flow).

## Сборка

```bash
git clone <repo>
cd TwitchPredict

# Создать .env (пример в .env.example)
cp .env.example .env
# Заполнить CLIENT_ID в .env

make build          # macOS (.app)
make build-win      # Windows x64 (.exe)
make build-win-arm  # Windows ARM64 (.exe)
```

Результат сборки — в `build/bin/`:
- macOS: `TwitchPredict.app`
- Windows: `twitchpredict.exe`

## Запуск

Открыть собранное приложение как обычную программу — двойным кликом по `.app` (macOS) или `.exe` (Windows).

Для разработки с live-reload:

```bash
make dev
```

## Авторизация (один раз)

1. При первом запуске в окне появляется кнопка **Войти через Twitch**
2. Откроется браузер со страницей верификации Twitch
3. В приложении отобразится **код** — ввести его на открывшейся странице
4. После подтверждения приложение автоматически авторизуется

Токены сохраняются в `.tokens.json` рядом с бинарником и переиспользуются при следующем запуске. Обновление токенов происходит автоматически.

## Использование

### Шаблоны
Сохранённые ставки отображаются в сетке. Нажать **Запустить** — ставка мгновенно появляется на канале.

### Создание ставки вручную
Форма внизу окна. Заполнить вопрос, длительность, варианты и нажать **Запустить**. Либо **Сохранить шаблон** для повторного использования.

### Управление активной ставкой
Карточка активной ставки появляется автоматически через EventSub (real-time):
- **Стоп-приём** — прекратить приём ставок, итог ещё не подведён
- **Клик по варианту** — завершить ставку с подтверждением, поинты распределяются
- **Отменить** — отменить ставку с подтверждением, все поинты возвращаются

### Язык интерфейса
Переключатель RU / UA / EN в хедере, слева от статуса стрима. Выбор сохраняется в localStorage.

## Лимиты Twitch API

| Поле | Ограничение |
|------|-------------|
| Вопрос ставки | макс. 45 символов |
| Вариант исхода | макс. 25 символов |
| Количество вариантов | от 2 до 10 |
| Длительность | 30–1800 секунд (0.5–30 минут) |
| Одновременно активных ставок | 1 |

Все ограничения проверяются на сервере перед отправкой в Twitch API.

## Структура проекта

```
TwitchPredict/
├── .env                  # CLIENT_ID — в git не попадает
├── .env.example          # Шаблон .env
├── .gitignore
├── Makefile
├── wails.json            # Конфигурация Wails
├── go.mod / go.sum
├── main.go               # Точка входа, инициализация Wails-приложения
├── frontend/
│   ├── index.html        # Разметка интерфейса
│   ├── app.js            # Логика: авторизация, ставки, шаблоны, i18n
│   └── style.css         # Стили (тёмная тема)
├── internal/
│   ├── auth/
│   │   └── auth.go       # Хранение OAuth-токенов в .tokens.json
│   ├── eventsub/
│   │   └── client.go     # EventSub WebSocket клиент (real-time события)
│   ├── twitch/
│   │   └── client.go     # Обёртка над Twitch Helix API (helix SDK)
│   └── server/
│       └── server.go     # Wails-биндинги, шаблоны, валидация, Device Code auth
└── build/
    ├── appicon.png
    ├── darwin/            # macOS-конфигурация (Info.plist)
    ├── windows/           # Windows-конфигурация (icon, manifest)
    └── bin/               # Результат сборки (в git не попадает)
```

## Makefile

| Команда | Действие |
|---------|----------|
| `make build` | Собрать `.app` для macOS |
| `make build-win` | Собрать `.exe` для Windows x64 |
| `make build-win-arm` | Собрать `.exe` для Windows ARM64 |
| `make dev` | Запустить в режиме разработки с live-reload |
| `make test` | Запустить тесты с race detector |
| `make test-fuzz` | Запустить fuzz-тесты (30 сек на пакет) |
| `make clean` | Удалить `build/bin/` |

## Twitch API

Используется [Helix API](https://dev.twitch.tv/docs/api/reference/) через библиотеку [nicklaw5/helix](https://github.com/nicklaw5/helix).

| Операция | Endpoint | Scope |
|----------|----------|-------|
| Авторизация (Device Code) | `POST id.twitch.tv/oauth2/device` | `channel:manage:predictions` |
| Обмен кода на токен | `POST id.twitch.tv/oauth2/token` | — |
| Получить текущего пользователя | `GET /helix/users` | — |
| Создать ставку | `POST /helix/predictions` | `channel:manage:predictions` |
| Получить ставки | `GET /helix/predictions` | `channel:manage:predictions` |
| Завершить/отменить/заблокировать | `PATCH /helix/predictions` | `channel:manage:predictions` |
| Статус стрима | `GET /helix/streams` | — |
| EventSub подписки | `POST /helix/eventsub/subscriptions` | — |
| EventSub WebSocket | `wss://eventsub.wss.twitch.tv/ws` | — |
