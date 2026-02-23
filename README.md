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
   - **OAuth Redirect URLs** (добавить все три — приложение автоматически выберет свободный порт):
     - `http://localhost:17384/auth/callback`
     - `http://localhost:27384/auth/callback`
     - `http://localhost:37384/auth/callback`
   - **Category**: Other
3. Сохранить **Client ID** и сгенерировать **Client Secret**

## Сборка

```bash
git clone <repo>
cd TwitchPredict

# Создать .env с кредами (пример в .env.example)
cp .env.example .env
# Заполнить CLIENT_ID и CLIENT_SECRET в .env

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
2. Откроется браузер — авторизоваться под **аккаунтом стримера** (не модератора)
3. После авторизации окно приложения автоматически вернётся на передний план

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
Переключатель RU / UA / EN в правом верхнем углу. Выбор сохраняется.

### Завершение
Кнопка **Выход** в правом углу хедера (с подтверждением). Закрытие окна также вызывает подтверждение.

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
├── .env                  # Креды (CLIENT_ID, CLIENT_SECRET) — в git не попадают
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
│       └── server.go     # Wails-биндинги, шаблоны, валидация, OAuth-колбэк
└── build/
    ├── appicon.png
    ├── darwin/            # macOS-конфигурация (Info.plist)
    ├── windows/           # Windows-конфигурация (icon, manifest)
    └── bin/               # Результат сборки (в git не попадает)
```

## Конфигурация (опционально)

Файл `config.yaml` рядом с бинарником. Если файла нет — используются дефолты.

```yaml
# Порты для OAuth-колбэка (приложение пробует по порядку, берёт первый свободный).
# Каждый порт должен быть зарегистрирован в Twitch dev console.
oauth_ports: [17384, 27384, 37384]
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
| Авторизация | `GET id.twitch.tv/oauth2/authorize` | `channel:manage:predictions` |
| Получить текущего пользователя | `GET /helix/users` | — |
| Создать ставку | `POST /helix/predictions` | `channel:manage:predictions` |
| Получить ставки | `GET /helix/predictions` | `channel:manage:predictions` |
| Завершить/отменить/заблокировать | `PATCH /helix/predictions` | `channel:manage:predictions` |
| Статус стрима | `GET /helix/streams` | — |
