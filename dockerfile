# ---------- Стадия 1: сборка ----------
# Версию Go поставьте такую же, как в вашем go.mod (строка "go 1.xx").
# Если версия в образе старее, чем в go.mod, сборка упадёт.
ARG GO_VERSION=1.24
FROM golang:${GO_VERSION}-alpine AS build

WORKDIR /src

# Сначала копируем только файлы зависимостей и скачиваем модули.
# Docker кэширует этот слой: пока go.mod/go.sum не менялись,
# зависимости не качаются заново при каждой пересборке.
COPY go.mod go.sum ./
RUN go mod download

# Теперь копируем весь исходный код
COPY . .

# CGO_ENABLED=0 даёт статический бинарник, который не зависит от системных библиотек.
# -ldflags="-s -w" убирает отладочную информацию, бинарник становится меньше.
# Собираем две программы: сам бот и утилиту миграций.
# SQL-файлы миграций вшиваются в бинарник через go:embed.
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/bot ./cmd/start \
 && CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/migrate ./cmd/migration

# ---------- Стадия 2: итоговый маленький образ ----------
FROM alpine:3.20

# ca-certificates нужны для HTTPS-запросов к Telegram и Gemini.
# Без них будет ошибка "x509: certificate signed by unknown authority".
# tzdata нужна, если вы работаете с часовыми поясами.
RUN apk add --no-cache ca-certificates tzdata

# Запускаем не от root: если в приложении найдут уязвимость,
# у злоумышленника будет меньше прав внутри контейнера
RUN adduser -D -u 10001 app
USER app

WORKDIR /app
COPY --from=build /out/bot /out/migrate ./

# По умолчанию запускается бот. Для миграций compose переопределит команду.
CMD ["./bot"]