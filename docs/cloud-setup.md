# Подготовка облачных PostgreSQL и Redis

На этом шаге используются две уже созданные базы Neon PostgreSQL 17 (для монолита и симулятора) и Upstash Redis с TLS. Имя базы симулятора берётся из URL; в шаблоне указан пример `ticketflow_simulator`. Команды выполняются из корня репозитория. Данные локальных баз не копируются; применяются только существующие SQL-файлы схемы. Render, Vercel и CI/CD относятся к следующим шагам.

## Переменные окружения

Создай личный файл, не перезаписывая существующий:

```sh
cp -n .env.cloud.example .env.cloud
chmod 600 .env.cloud
git check-ignore -v .env.cloud
```

Внеси реальные значения в `.env.cloud` локально. Не присылай файл в чат. Он исключён из Git и Docker-контекста; `.env.cloud.example` можно коммитить. Приложения читают окружение процесса и сами не загружают env-файлы.

| Переменная | Назначение |
| --- | --- |
| `DATABASE_URL` | Neon `ticketflow`, приложение монолита |
| `PAYMENT_DATABASE_URL` | Neon `ticketflow_simulator`, отдельный симулятор |
| `DATABASE_MIGRATION_URL` | Прямое подключение `psql` к `ticketflow` |
| `PAYMENT_DATABASE_MIGRATION_URL` | Прямое подключение `psql` к `ticketflow_simulator` |
| `REDIS_URL` | Upstash TCP URL `rediss://default:REPLACE_URL_ENCODED_PASSWORD@REPLACE_ENDPOINT.upstash.io:6379/0` с правом записи |

Имена баз в пути URL должны совпадать с именами в Neon; имя проекта Neon может отличаться от имени базы. Для приложений бери pooled endpoint из Connect; для миграций отключи pooling и возьми direct endpoint без `-pooler`. Не подставляй URL одной базы в переменные другой. [Выбор подключения Neon](https://neon.com/docs/connect/connection-pooling)

В PostgreSQL URL шаблона задано `sslmode=verify-full&sslrootcert=system`: соединение зашифровано, проверяются цепочка сертификата и имя сервера через системные корневые сертификаты. Установленный pgx v5.13.0 поддерживает эти параметры. Для `psql` нужен клиент версии 16 или новее с системным хранилищем CA (на машине автора проверен `psql 18.3`). В обоих Dockerfile явно устанавливается `ca-certificates`. Не меняй `sslmode` на `disable` для облака. [TLS в Neon](https://neon.com/docs/connect/connect-securely)

Параметры `pool_*` в URL приложений ограничивают каждый пул пятью соединениями, оставляют нулевой минимум и закрывают неиспользуемые соединения через две минуты при проверке раз в 30 секунд. В `psql` эти параметры не поддерживаются, поэтому URL миграций отдельные. Локальный Compose продолжает использовать прежние настройки. `connect_timeout=10` ограничивает подключение, но не отменяет более короткий Go context: начальный `Ping` симулятора по текущему коду ограничен тремя секундами, монолита — десятью. Холодный старт Neon ещё не измерялся.

В `REDIS_URL` используй TCP credentials из Upstash, а не `UPSTASH_REDIS_REST_URL` или REST token. Схема `rediss://` включает TLS с проверкой сертификата и имени сервера (минимум TLS 1.2). Сохраняются RESP2, база 0 и поддержка тайм-аутов из context. Клиент остаётся `github.com/redis/go-redis/v9` v9.24.1. Используемые приложением команды — `PING`, `GET`, `SET` с TTL и `DEL` — совместимы с Upstash Redis API; внешнее подключение на этом шаге не проверялось. [Redis API Upstash](https://upstash.com/docs/redis/howto/connect-client) · [Подключение go-redis](https://redis.io/docs/latest/develop/clients/go/connect/)

`REDIS_URL` имеет приоритет над `REDIS_ADDR`. Если URL задан, но некорректен, приложение завершает запуск с ошибкой без вывода строки с паролем. Когда URL не задан, работает прежний `REDIS_ADDR` без TLS и пароля для локального Redis. `DEMO_ACCOUNTS_ENABLED=false` предотвращает автоматическое создание демо-пользователей в облачной базе.

Значения URL оставляй в одинарных кавычках: иначе `&` в shell будет иметь специальный смысл. Логин и пароль внутри URL должны быть percent-encoded; уже закодированный пароль повторно не кодируй. Для загрузки переменных используй отдельное окно терминала:

```sh
set -a
source ./.env.cloud
set +a
```

## Проверка TLS и назначения баз

Эти команды выполняешь самостоятельно после заполнения файла; они только читают данные подключения:

```sh
psql -X --dbname="$DATABASE_MIGRATION_URL" -v ON_ERROR_STOP=1 -c '\conninfo' -c 'SELECT current_database();' -c '\dt public.*'
psql -X --dbname="$PAYMENT_DATABASE_MIGRATION_URL" -v ON_ERROR_STOP=1 -c '\conninfo' -c 'SELECT current_database();' -c '\dt public.*'
```

Ожидаются SSL-соединение и имена баз из URL: `ticketflow` для монолита и фактическое имя базы симулятора. Для первичной установки ниже базы должны быть пустыми. `\dt` до установки не должен показывать таблицы приложения. Не запускай первичные миграции повторно на заполненной схеме: в проекте нет учёта версий миграций, а часть SQL не идемпотентна.

## Миграции базы монолита

Один вызов `psql` применяет файлы по порядку и останавливается на первой ошибке. Если команда завершилась ошибкой, сначала выясни, какие файлы успели примениться; повторять весь набор автоматически нельзя. Все файлы не объединяются в общую транзакцию: миграция `004` уже содержит собственные `BEGIN`/`COMMIT`.

```sh
psql -X --dbname="$DATABASE_MIGRATION_URL" -v ON_ERROR_STOP=1 \
  -f migrations/001_create_users.sql \
  -f migrations/002_create_events.sql \
  -f migrations/003_create_seats.sql \
  -f migrations/004_event_price_whole_ruble.sql \
  -f migrations/005_create_booking.sql \
  -f migrations/006_create_payment_attempts.sql \
  -f migrations/007_create_ticket.sql \
  -f migrations/009_add_counter_payment_attempts.sql
```

**Файл `migrations/008_init_payment_simulator.sql` в Neon не запускай.** Это локальный bootstrap Docker: `CREATE DATABASE`, переключение через `\connect` и включение SQL по пути внутри контейнера. Облачная база симулятора уже создана отдельно; её схему применяет следующая команда.

## Миграция базы симулятора

```sh
psql -X --dbname="$PAYMENT_DATABASE_MIGRATION_URL" -v ON_ERROR_STOP=1 \
  -f payment-simulator/migrations/001_create_payment_results.sql
```

Проверка результата:

```sh
psql -X --dbname="$DATABASE_MIGRATION_URL" -v ON_ERROR_STOP=1 -c '\dt public.*' -c '\d payment_attempts'
psql -X --dbname="$PAYMENT_DATABASE_MIGRATION_URL" -v ON_ERROR_STOP=1 -c '\dt public.*' -c '\d payments_results'
```

В монолите ожидаются шесть таблиц (`users`, `events`, `seats`, `bookings`, `payment_attempts`, `tickets`), у попыток оплаты — `failure_count` и `next_try`. В базе симулятора ожидается `payments_results`. Миграции не создают пользователей, события, брони или платежи.

## Запуск Go на хосте с облачными хранилищами

После миграций можно запустить симулятор и монолит в двух отдельных терминалах. В каждом сначала загрузи `.env.cloud` командами выше, затем выполни соответственно:

```sh
# Терминал 1
go run ./payment-simulator
```

```sh
# Терминал 2
go run .
```

Это подключит процессы к облачным базам и Redis. Начальный `Ping` Redis виден в логе; при его ошибке монолит по прежнему поведению продолжает запуск, поэтому один ответ `/health` не подтверждает доступность Redis или БД. Проверку входа и создания сессии можно выполнить вручную после запуска. Не запускай интеграционные и нагрузочные тесты с облачными URL; не задавай их в `TEST_DATABASE_URL`.

## Промежуточный стенд в Docker

После применения миграций запусти frontend, Go API и Payment Simulator одной командой из корня проекта:

```sh
docker compose -f compose.cloud.yaml --env-file .env.cloud up --build -d
```

Frontend доступен на `http://localhost:3001`, API напрямую — на `http://localhost:8081`. Nginx передаёт `/api/*` сервису `app:8080` по общей сети Compose; Go API обращается к `payment-simulator:50051` в той же сети. URL Neon и Upstash берутся из `.env.cloud`; URL для миграций в контейнеры не передаются. В этом Compose только три приложения: локальные PostgreSQL и Redis не запускаются. Имена проекта и сети отделены от обычного локального Compose, а порты не пересекаются с его 3000 и 8080.

Промежуточный Compose включает `DEMO_ACCOUNTS_ENABLED=true`, чтобы на странице входа появились готовые артист (`a@example.com`, пароль `a`) и покупатель (`b@example.com`, пароль `b`). При запуске Go API создаёт отсутствующие аккаунты в Neon. Существующие аккаунты не перезаписываются: карточка показывается только при совпадении роли и пароля. Значение `DEMO_ACCOUNTS_ENABLED=false` в `.env.cloud.example` по-прежнему относится к отдельному запуску Go на хосте.

Проверка состояния и остановка только этого стенда:

```sh
docker compose -f compose.cloud.yaml --env-file .env.cloud ps
docker compose -f compose.cloud.yaml --env-file .env.cloud down
```

Если имя базы симулятора в Neon отличается от примера `ticketflow_simulator`, укажи фактическое имя в путях `PAYMENT_DATABASE_URL` и `PAYMENT_DATABASE_MIGRATION_URL` и используй его при проверке `current_database()`.

## Подготовленный образ для Render

Для ручного развёртывания создай один **Web Service** на плане Free из репозитория. Выбери Docker, укажи **Dockerfile Path** `./Dockerfile.render` и корень репозитория как build context. Не задавай отдельный Docker Command: образ запускает оба Go-приложения через свой `CMD`. В настройках Health Checks укажи путь `/health`. [Docker на Render](https://render.com/docs/docker) · [HTTP health checks](https://render.com/docs/health-checks)

В Render добавь только три обязательных секрета окружения, подставляя значения из своего `.env.cloud` вручную:

| Переменная | Значение |
| --- | --- |
| `DATABASE_URL` | Pooled URL Neon базы монолита |
| `PAYMENT_DATABASE_URL` | Pooled URL Neon базы симулятора |
| `REDIS_URL` | TCP `rediss://` URL Upstash |

`PORT` Render задаёт для Web Service (по умолчанию `10000`); образ имеет тот же локальный default. `PAYMENT_GRPC_ADDR=127.0.0.1:50051` и `PAYMENT_SIMULATOR_ADDR=127.0.0.1:50051` выставляет стартовый скрипт внутри контейнера. Их не нужно добавлять в Render; gRPC-порт наружу не публикуется. `EVENTS_CACHE_ENABLED` необязателен (по умолчанию кэш включён), `DEMO_ACCOUNTS_ENABLED` необязателен (в образе по умолчанию `false`). Не добавляй `DATABASE_MIGRATION_URL`, `PAYMENT_DATABASE_MIGRATION_URL`, `REDIS_ADDR`, `TEST_DATABASE_URL` или содержимое `.env.cloud` в настройки сборки либо репозиторий. Миграции уже применяются отдельно.

`/health` отвечает без запросов к PostgreSQL и Redis. Стартовый скрипт ждёт TCP-готовности локального gRPC-сервера перед запуском HTTP; реальный вызов `ProcessPayment` с некорректным ID при локальной проверке вернул `InvalidArgument` без обращения к БД. При завершении любого процесса скрипт останавливает другой. При SIGTERM сначала даёт HTTP-приложению завершить работу, затем останавливает симулятор. Итоговый образ содержит CA-сертификаты для TLS к Neon и Upstash. На Render HTTPS завершается перед контейнером, а существующая сессионная cookie всегда имеет `Secure`, `HttpOnly` и `SameSite=Lax`.

## Подготовленный frontend для Vercel Hobby

Когда локальные изменения будут опубликованы в репозитории и ты решишь развернуть frontend, при ручном создании проекта Vercel выбери этот репозиторий и укажи **Root Directory** `frontend`, **Framework Preset** `Vite`, **Build Command** `npm run build`, **Output Directory** `dist` и **Install Command** `npm ci`. Файл `frontend/vercel.json` должен находиться в корне выбранного проекта. Пока изменения не отправлены в GitHub, импорт репозитория на Vercel их не увидит. Для frontend не нужны переменные окружения с URL PostgreSQL, Redis или другими секретами.

Frontend обращается к API через относительные пути `/api/*`. Первое правило Vercel передаёт их на `https://ticketflow-oa8i.onrender.com/*`, убирая `/api`, потому что Go-маршруты начинаются с `/login`, `/events` и т. п. Следующее правило отдаёт `index.html` для вложенных маршрутов SPA. Запрос и ответ остаются на домене Vercel в браузере: cookie передаётся вместе с запросом `/api/*`, а `Set-Cookie` от Go возвращается через прокси. У сессионной cookie нет атрибута `Domain`, поэтому браузер привязывает её к домену frontend; `HttpOnly`, `Secure` и `SameSite=Lax` остаются прежними. Сайт должен открываться по HTTPS.

Для всех `/api/*` задан `Cache-Control: private, no-store`, `Vercel-CDN-Cache-Control: no-store` и отключено кэширование внешнего rewrite. Так ответы с личными данными и авторизованные ответы не сохраняются CDN. Поскольку Render Free может просыпаться около минуты, frontend ждёт ответ API до 90 секунд; лимит Vercel для внешнего прокси составляет 120 секунд. Это не гарантирует, что первый запрос после сна Render сразу ответит JSON: при временной странице пробуждения может потребоваться повторить действие. [Rewrites Vercel](https://vercel.com/docs/routing/rewrites) · [Кэширование внешних rewrites](https://vercel.com/changelog/vercels-cdn-now-respects-cache-control-headers-from-external-origins-by-default) · [Лимиты Vercel](https://vercel.com/docs/limits) · [Поведение Render Free](https://render.com/docs/faq)

После ручного развёртывания проверь `/api/health` и `/api/events` на домене Vercel, затем вход и `/api/me` в браузере. В ответе на `/api/login` должны остаться `Set-Cookie` с `HttpOnly; Secure; SameSite=Lax` и отсутствие `Domain`; запрос `/api/me` должен отправлять cookie и возвращать текущего пользователя. Обнови страницу на вложенном маршруте, например `/events/1`: должен загрузиться frontend, а не страница 404. Эти сетевые проверки через домен Vercel возможны только после ручного развёртывания.

## Обычный локальный запуск

В отдельном терминале, без загрузки `.env.cloud`:

```sh
docker compose up --build -d
```

`compose.yaml` явно передаёт локальные `DATABASE_URL`, `REDIS_ADDR` и адрес симулятора; `REDIS_URL` хоста в контейнер не передаётся. База симулятора по умолчанию тоже локальная. Не используй `.env.cloud` как `--env-file` для переключения этого Compose на облако: он остаётся локальным стендом. При возврате к локальному `go run .` после облачного запуска убери `REDIS_URL` из окружения и загрузи локальный `.env`.
