# Интероп-прогон с живым Synapse

Статус: **прогон выполнен, расхождений нет** (02.12.2026, v1.165.3, Synapse 1.165.0).

## Результат прогона 02.12.2026

```
preflight: 8 проверок, 0 провалов
сценарий invite/join a.test → synapse.test                       OK  состояние 1:1 (8 ключей)
сценарий invite/join synapse.test → a.test                       OK  состояние 1:1 (8 ключей)
сценарий 10 сообщений и порядок                                  OK  состояние 1:1
сценарий членство от a.test при Synapse в комнате                OK  6 сверок 1:1
сценарий конфликт power_levels                                   OK  состояние 1:1
сценарий leave/rejoin                                            OK  Synapse вышел и вернулся
сценарий ban/unban                                               OK  бан принят Synapse, bob вернулся
сценарий backfill после простоя                                  OK  состояние 1:1
PASS: интероп с Synapse — расхождений нет (16 сверок)
```

Задержка доставки сообщения a.test → Synapse (запись в syngod-a до приема транзакции
Synapse): 7-80 мс. До v1.165.3 очередь федерации опрашивалась раз в 5 с без пробуждения
при постановке, и событие ждало отправки до 5 с (на прогоне 01.12 - около 4 с).

Прогон шёл **с включённой проверкой подписей**: `insecure_skip_signature_verify` из стендового
конфига убран, `interop.sh` отказывается принимать результат, если флаг вернули.

## Находка 01.12.2026: Synapse отвергал изменения членства от syngo

До v1.165.2 Synapse 1.165 отвергал события членства, которые шлет syngo, пока Synapse
остается в комнате (проверено на этом стенде):

| Событие от a.test | Ответ Synapse |
|---|---|
| ban, kick | `has unexpected auth_event for ('m.room.join_rules', '')` (правило 2.b) |
| unban | ссылается на отвергнутый ban (правило 2.3) |
| свой leave, повторный join | `has duplicate auth_events for ('m.room.member', ...)` (правило 2.a) |

Причина - свой выбор `auth_events` в syngo (`join_rules` для любого `m.room.member`, членство
отправителя дважды). С v1.165.2 выбор идет по алгоритму спецификации
(`auth.AuthTypesForEvent`), а входящие события с лишними записями `auth_events` syngo
отвергает, как Synapse.

Прогон 19.11 этого не ловил: повторный вход Synapse в leave/rejoin получал 404 (не было
`server_name`), дальше Synapse был вне комнаты, а `syngo-interop` считал пустое состояние у
Synapse совпадением; сценарий проверял только последнюю сверку. Сейчас сверка повторяется до
совпадения (`-wait`) и требует Synapse в комнате (`-require-peer`), каждый шаг сценария
обязателен, а принятие бана проверяется по членству bob в самом Synapse.

## Как запустить

```sh
make stand-interop     # deploy/stand/interop.sh — поднимет стенд + Synapse, прогонит сценарии,
                       # сравнит room_state, перезапишет этот файл кратким вердиктом
make stand-interop-keep  # то же, но стенд остаётся поднятым для разбора расхождений
```

Что поднимается:

- `syngod-a` (`a.test`) с HTTPS на 8448 (`config-a-interop.yaml`, `server.tls_*`);
- `syngod-b` (`b.test`) — для базового smoke-сценария;
- `synapse` — `matrixdotorg/synapse:v1.165.0` (pin по референсу ADR-0002, клон `40f63e0`),
  `server_name: synapse.test`, федерация по HTTPS с самоподписанным CA
  (`deploy/stand/interop/certs.sh`), `trusted_key_servers: []` — никаких внешних вызовов.

## Сценарии

| Сценарий | Что проверяется |
|---|---|
| invite/join a.test → synapse.test | приглашение с нашего сервера, входящий `make_join`/`send_join` |
| invite/join synapse.test → a.test | исходящий `Joiner.Join` к живому Synapse |
| 10 сообщений | доставка `m.room.message` федерацией и порядок в `/messages` |
| членство от a.test при Synapse в комнате | вход по приглашению, ban/unban, kick, повторный вход и свой leave локального пользователя: Synapse принимает каждое событие |
| конфликт power_levels | красный/зелёный конфликт: оба сервера пишут `m.room.power_levels` |
| leave/rejoin | `m.room.member` leave Synapse и повторный join по новому приглашению |
| ban/unban | бан bob принят Synapse (bob вне комнаты в Synapse), unban, возврат bob по приглашению |
| backfill после простоя | наш сервер остановлен, Synapse пишет 5 событий, после старта — догон |

После **каждого** шага `cmd/syngo-interop` сравнивает `room_state` нашего сервера (PostgreSQL)
с `GET /_synapse/admin/v1/rooms/{roomId}/state` и падает с ненулевым кодом при любом
расхождении, выгружая JSON (`deploy/stand/interop-state.json`).

## Критерий приёмки

Все сценарии — состояния совпадают 1:1, ни одного state reset; расхождения описываются как
баги с минимальным примером и оформляются отдельной задачей или ADR.

## Preflight федерации

`deploy/stand/interop.sh` перед сценариями запускает `deploy/stand/preflight.sh` — он проверяет
каждый хоп отдельно и печатает вердикт: hosts на хосте (`a.test`/`b.test` → 127.0.0.2,
`synapse.test` → 127.0.0.1), TLS до Synapse и до `a.test`, **доступность
`https://a.test:8448/_matrix/key/v2/server` из контейнера Synapse** (именно здесь возникал 401
«Failed to find any key»), а также видимость `synapse.test:8448` из контейнера A. Провал любого
хопа останавливает прогон с конкретной причиной, а не общим «invite не доставлен».

## Сеть стенда

Synapse `v1.165.0` работает в **host-сети**: его Twisted-резолвер не читает `/etc/hosts`
контейнера и не видит docker-алиасы (`DNSLookupError` на `a.test`, хотя `getaddrinfo` в
контейнере отвечал). Поэтому участники стенда резолвятся через `/etc/hosts` хоста
(`a.test`, `b.test`, `synapse.test` → 127.0.0.1 — `interop.sh` добавляет записи сам),
Syngod A публикует федеративный 8448 на хост, а PostgreSQL — только на `127.0.0.1:5432`.

## Ограничения стенда

- Кластер PostgreSQL стенда создаётся с локалью по умолчанию (не `C`), поэтому в
  `deploy/stand/synapse/homeserver.yaml` включён `allow_unsafe_locale: true`. Для
  синтетических данных тестового контура это безопасно, в проде нужен `initdb` с локалью `C`.
- Приватный ключ `deploy/stand/certs/synapse.test.key` доступен на чтение (`chmod 644`),
  иначе Synapse (uid 991) не прочитает его из read-only bind-mount. Это допустимо только для
  самоподписанного сертификата стенда.

## Client API для сценариев

`PUT /rooms/{id}/state/{type}/{key}`, `GET /rooms/{id}/state`, `POST /kick`, `/ban`, `/unban`
и `PUT /redact/{eventId}/{txnId}` реализованы (плюс `GET /rooms/{id}/members`,
`/joined_members`, `/aliases`, `/directory/room/{alias}`, `/refresh`, `/register/available`,
`/delete_devices`). Сценарии конфликта power_levels и ban/unban больше не упираются
в 404 на нашем сервере.
