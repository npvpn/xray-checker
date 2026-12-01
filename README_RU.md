# Xray Checker

[![GitHub Release](https://img.shields.io/github/v/release/kutovoys/xray-checker?style=flat&color=blue)](https://github.com/kutovoys/xray-checker/releases/latest)
[![GitHub Actions Workflow Status](https://img.shields.io/github/actions/workflow/status/kutovoys/xray-checker/build-publish.yml)](https://github.com/kutovoys/xray-checker/actions/workflows/build-publish.yml)
[![DockerHub](https://img.shields.io/badge/DockerHub-kutovoys%2Fxray--checker-blue)](https://hub.docker.com/r/kutovoys/xray-checker/)
[![Documentation](https://img.shields.io/badge/docs-xray--checker.kutovoy.dev-blue)](https://xray-checker.kutovoy.dev/)
[![Live Demo](https://img.shields.io/badge/demo-live-brightgreen)](https://demo-xray-checker.kutovoy.dev/)
[![Telegram Chat](https://img.shields.io/badge/Telegram-Chat-blue?logo=telegram)](https://t.me/+uZCGx_FRY0tiOGIy)
[![GitHub License](https://img.shields.io/github/license/kutovoys/xray-checker?color=greeen)](https://github.com/kutovoys/xray-checker/blob/main/LICENSE)
[![ru](https://img.shields.io/badge/lang-ru-blue)](https://github.com/kutovoys/xray-checker/blob/main/README_RU.md)
[![en](https://img.shields.io/badge/lang-en-red)](https://github.com/kutovoys/xray-checker/blob/main/README.md)

Xray Checker - это инструмент для мониторинга доступности прокси-серверов с поддержкой протоколов VLESS, VMess, Trojan и Shadowsocks. Он автоматически тестирует соединения через Xray Core и предоставляет метрики для Prometheus, а также API-эндпоинты для интеграции с системами мониторинга.

<div align="center">
  <img src=".github/screen/xray-checker.webp" alt="Dashboard Screenshot">
</div>

> [!TIP]
> **Попробуйте демо:** Посмотрите Xray Checker в действии на [demo-xray-checker.kutovoy.dev](https://demo-xray-checker.kutovoy.dev/)

## 🚀 Основные возможности

- 🔍 Мониторинг работоспособности Xray-прокси серверов (VLESS, VMess, Trojan, Shadowsocks)
- 🔄 Автоматическое обновление конфигурации из подписки (поддержка нескольких подписок)
- 📊 Экспорт метрик в формате Prometheus с поддержкой Pushgateway
- 🌐 REST API с документацией OpenAPI/Swagger
- 🌓 Веб-интерфейс с темной/светлой темой
- 🎨 Полная кастомизация веб-интерфейса (свой логотип, стили или весь шаблон)
- 📄 Публичная страница статуса для VPN-сервисов (без аутентификации)
- 📥 Эндпоинты для интеграции с системами мониторинга (Uptime Kuma и др.)
- 🔒 Защита метрик и веб-интерфейса с помощью Basic Auth
- 🐳 Поддержка Docker и Docker Compose
- 🌍 Автоматическое управление geo-файлами (geoip.dat, geosite.dat)
- 📝 Гибкая загрузка конфигурации:
  - URL-подписки (base64, JSON)
  - Share-ссылки (vless://, vmess://, trojan://, ss://)
  - JSON-файлы конфигурации
  - Папки с конфигурациями

Полный список возможностей доступен в [документации](https://xray-checker.kutovoy.dev/ru/intro/features).

## 🚀 Быстрый старт

### Проба доступности подписки NPVPN через Docker

Проба загружает узлы из подписки, проверяет их доступность из сети, где
запущен контейнер, и отправляет результаты во внешний мониторинг NPVPN. Пример использует
[форк NPVPN](https://github.com/npvpn/xray-checker) версии `v1.0.2`.

Перед запуском задайте в оболочке следующие переменные.

- `SUBSCRIPTION_BASE_URL` — базовый HTTPS-адрес подписки без завершающего `/`.
- `SUBSCRIPTION_KEY` — ключ из адреса подписки между `/sub/` и `/v2ray-json`.
- `REPORT_URL` — адрес приёма отчётов NPVPN:
  `https://bot.rutest.npvpn.net:3001/xray-probe/npvpn/report`.
- `REPORT_TOKEN` — значение `XRAY_PROBE_REPORT_TOKEN` из файла
  `/home/monitoring/.env` на rutest (`bot.rutest.npvpn.net`). При наличии SSH-доступа
  к серверу возьмите значение из этого файла и задайте его локально перед запуском пробы.

Укажите уникальный идентификатор пробы в `PROBE_SLUG` и регион в
`PROBE_REGION`. Эти поля обязательны при отправке отчётов. `PROBE_NAME`
задаёт отображаемое имя пробы, `PROBE_CITY` — город, `PROBE_OPERATOR` — оператора сети.

```bash
docker run -d \
  --name xray-probe \
  --restart unless-stopped \
  -e "SUBSCRIPTION_URL=${SUBSCRIPTION_BASE_URL:?}/sub/${SUBSCRIPTION_KEY:?}/v2ray-json" \
  -e SUBSCRIPTION_JSON_FORMAT=true \
  -e PROXY_RESOLVE_DOMAINS=true \
  -e PROXY_CHECK_INTERVAL=120 \
  -e PROXY_CHECK_METHOD=download \
  -e "PROXY_DOWNLOAD_URL=${PROXY_DOWNLOAD_URL:-https://speed.cloudflare.com/__down?bytes=100000}" \
  -e PROXY_DOWNLOAD_MIN_SIZE=51200 \
  -e PROXY_DOWNLOAD_TIMEOUT=60 \
  -e "REPORT_URL=${REPORT_URL:?}" \
  -e "REPORT_TOKEN=${REPORT_TOKEN:?}" \
  -e PROBE_SLUG=krsk-rostelecom-home \
  -e PROBE_NAME="Домашняя проба" \
  -e PROBE_REGION="Красноярский край" \
  -e PROBE_CITY=Красноярск \
  -e PROBE_OPERATOR=Ростелеком \
  -p 2112:2112 \
  npvpn/xray-checker:v1.0.2
```

Если источник Cloudflare недоступен из проверяемой сети, перед запуском
той же команды задайте `PROXY_DOWNLOAD_URL=https://proof.ovh.net/files/1Mb.dat`
в оболочке. Это стандартный источник для метода `download` в версии `v1.0.2`.

После запуска откройте веб-интерфейс на порту `2112` и проверьте журналы
командой `docker logs xray-probe`. Успешная проверка методом `download`
требует HTTP-ответа 2xx и загрузки как минимум 51 200 байт.

### Переменные окружения пробы

Значения по умолчанию приведены для `v1.0.2`. Пример запуска выше задаёт
свои значения для интервала и метода проверки.

| Переменная | Назначение | По умолчанию |
| --- | --- | --- |
| `SUBSCRIPTION_URL` | Источник списка узлов. Поддерживаются URL подписки, base64, `file://`, `folder://` и несколько источников через запятую. | Обязательна |
| `SUBSCRIPTION_JSON_FORMAT` | Запрашивает у панели полные JSON-конфигурации узлов. | `false` |
| `SUBSCRIPTION_UPDATE` | Обновляет подписку перед каждым циклом проверки. | `true` |
| `SUBSCRIPTION_UPDATE_INTERVAL` | Совместимость со старыми конфигурациями. Частоту обновления задаёт цикл проверки. | `300` |
| `PROXY_CHECK_INTERVAL` | Интервал между циклами проверки узлов в секундах. | `300` |
| `PROXY_CHECK_METHOD` | Метод проверки. `ip` сравнивает внешний IP с IP через узел, `status` проверяет HTTP-ответ, `download` скачивает файл. | `ip` |
| `PROXY_IP_CHECK_URL` | URL сервиса, возвращающего IP в виде текста, для метода `ip`. | `https://api.ipify.org?format=text` |
| `PROXY_STATUS_CHECK_URL` | URL для HTTP GET при методе `status`. Успешным считается ответ 2xx. | `http://cp.cloudflare.com/generate_204` |
| `PROXY_DOWNLOAD_URL` | URL файла для метода `download`. | `https://proof.ovh.net/files/1Mb.dat` |
| `PROXY_DOWNLOAD_TIMEOUT` | Таймаут загрузки при методе `download` в секундах. | `60` |
| `PROXY_DOWNLOAD_MIN_SIZE` | Минимальный объём загрузки при методе `download` в байтах. | `51200` |
| `PROXY_TIMEOUT` | Таймаут HTTP-запроса для методов `ip` и `status` в секундах. | `30` |
| `SIMULATE_LATENCY` | Добавляет измеренную задержку в ответы `/config/{id}`. | `true` |
| `PROXY_RESOLVE_DOMAINS` | Разрешает домены узлов в IP-адреса и создаёт отдельную конфигурацию для каждого IP. | `false` |
| `XRAY_START_PORT` | Первый локальный порт SOCKS5. Следующим узлам назначаются порты по порядку. | `10000` |
| `XRAY_LOG_LEVEL` | Уровень логов Xray Core. Допустимые значения — `debug`, `info`, `warning`, `error`, `none`. | `none` |
| `METRICS_HOST` | Адрес прослушивания веб-интерфейса, API и метрик. | `0.0.0.0` |
| `METRICS_PORT` | Порт веб-интерфейса, API и метрик. | `2112` |
| `METRICS_PROTECTED` | Включает Basic Auth для защищённых маршрутов. | `false` |
| `METRICS_USERNAME` | Имя пользователя Basic Auth. | `metricsUser` |
| `METRICS_PASSWORD` | Пароль Basic Auth. При включении Basic Auth задайте свой пароль. | `MetricsVeryHardPassword` |
| `METRICS_INSTANCE` | Значение метки `instance` в Prometheus. | Пусто |
| `METRICS_PUSH_URL` | URL Prometheus Pushgateway для отправки метрик. | Пусто |
| `METRICS_BASE_PATH` | Префикс путей веб-интерфейса и API, например `/xray`. | Пусто |
| `WEB_SHOW_DETAILS` | Показывает IP-адреса и порты узлов в веб-интерфейсе. | `false` |
| `WEB_PUBLIC` | Открывает дашборд без авторизации при `METRICS_PROTECTED=true`. | `false` |
| `WEB_CUSTOM_ASSETS_PATH` | Путь к пользовательским файлам веб-интерфейса. | Пусто |
| `REPORT_URL` | URL приёма отчётов во внешнем мониторинге. Пустое значение отключает отправку. | Пусто |
| `REPORT_TOKEN` | Bearer-токен для отправки отчётов. Обязателен при заданном `REPORT_URL`. | Пусто |
| `LOG_LEVEL` | Уровень логов Xray Checker. Допустимые значения — `debug`, `info`, `warn`, `error`, `none`. | `info` |
| `RUN_ONCE` | Завершает процесс после одного цикла проверки. | `false` |

### Docker без отправки отчётов

```bash
docker run -d \
  -e SUBSCRIPTION_URL=https://your-subscription-url/sub \
  -p 2112:2112 \
  youruser/xray-checker:latest
```

### Docker Compose

```yaml
services:
  xray-checker:
    image: youruser/xray-checker:latest
    restart: unless-stopped
    environment:
      - SUBSCRIPTION_URL=https://your-subscription-url/sub
      - PROXY_CHECK_INTERVAL=300
      - PROXY_CHECK_METHOD=download
      - REPORT_URL=https://your-domain/vpn_bot/xray-probe/report
      - REPORT_TOKEN=your-secret-token
      - PROBE_SLUG=msk-beeline-ivan
      - PROBE_NAME=Иван, Москва
      - PROBE_REGION=Москва
      - PROBE_OPERATOR=Beeline
    ports:
      - "2112:2112"
```

Подробная документация по установке и настройке доступна на [xray-checker.kutovoy.dev](https://xray-checker.kutovoy.dev/ru/intro/quick-start)

## 📈 Статистика проекта

<a href="https://star-history.com/#kutovoys/xray-checker&Date">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=kutovoys/xray-checker&type=Date&theme=dark" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=kutovoys/xray-checker&type=Date" />
   <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=kutovoys/xray-checker&type=Date" />
 </picture>
</a>

## 🤝 Участие в разработке

Мы рады любому вкладу в развитие Xray Checker! Если вы хотите помочь:

1. Сделайте форк репозитория
2. Создайте ветку для ваших изменений
3. Внесите изменения и протестируйте их
4. Создайте Pull Request

Подробнее о том, как внести свой вклад, читайте в [руководстве для контрибьюторов](https://xray-checker.kutovoy.dev/ru/contributing/development-guide).

<p align="center">
Спасибо всем контрибьюторам, которые помогли улучшить Xray Checker:
</p>
<p align="center">
<a href="https://github.com/kutovoys/xray-checker/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=kutovoys/xray-checker" />
</a>
</p>
<p align="center">
  Сделано с помощью <a rel="noopener noreferrer" target="_blank" href="https://contrib.rocks">contrib.rocks</a>
</p>

---

## Рекомендация VPN

Для безопасного и надежного доступа в интернет мы рекомендуем [BlancVPN](https://getblancvpn.com/pricing?promo=klugscl&ref=xc-readme). Используйте промокод `KLUGSCL` для получения скидки 15% на вашу подписку.
