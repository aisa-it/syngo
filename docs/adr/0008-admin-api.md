# ADR-0008: собственный admin-контур (не Synapse-compatible)

Дата: 19.11.2026. Статус: предложен.

## Контекст

Admin API Synapse (`/_synapse/admin/v1/*`) не входит в спецификацию Matrix и является частным
интерфейсом Synapse. Нам нужен эксплуатационный контур: пользователи, комнаты, медиа, аудит.
Копировать формат Synapse целиком не обязательно и рискованно (внутренние идентификаторы,
разные форматы ошибок), но и ломать привычные инструменты не хочется.

`docs/api-scope.md` §4 фиксирует: «Admin API Synapse не входит в спеку; у нас будет собственный
admin-контур (отдельно)». Эта ADR — предложение по формату до реализации.

## Решение (предлагается)

1. **Префикс:** `/_syngo/admin/v1/*`. Не пересекается с `/_synapse/*` и Client-Server API,
   явно показывает, что контракт наш.
2. **Авторизация:** отдельный admin-токен, не пользовательский access token.
   - `users.is_admin` уже есть в схеме — используем его для выдачи admin-токена.
   - `POST /_syngo/admin/v1/login` с логином/паролем админа → `admin_token` (хранится как
     обычный access token с отдельным scope `admin`; TTL по конфигу, по умолчанию **12 ч**).
   - Все admin-эндпоинты требуют `Authorization: Bearer <admin_token>`; пользовательские токены
     отклоняются с 403, даже если `is_admin = true` (явное разделение контуров).
   - Отдельная секция конфига: `admin.enabled`, `admin.token_ttl` (по умолчанию **12 ч**, как в
     `config.Default()`), `admin.audit_retention`.
3. **Формат:** JSON, ошибки `{errcode, error}` как в CS-API (переиспользуем коды), списки —
   `{items: [...], total: N, next_token: "..."}` для пагинации.
4. **Минимальный набор (v1):**
   - пользователи: `GET /users`, `GET /users/{userId}`, `POST /users/{userId}/deactivate`,
     `POST /users/{userId}/password` (сброс), `POST /users/{userId}/admin` (выдать/снять роль);
   - комнаты: `GET /rooms`, `GET /rooms/{roomId}`, `POST /rooms/{roomId}/delete`,
     `POST /rooms/{roomId}/leave` (от имени сервера);
   - медиа: `GET /media`, `POST /media/{serverName}/{mediaId}/quarantine`,
     `DELETE /media/{serverName}/{mediaId}/quarantine`;
   - аудит: `GET /audit?since=&limit=`.
5. **Аудит:** таблица `admin_audit(id, actor, action, target, details jsonb, created_at)`.
   Пишутся все изменяющие операции (деактивация, сброс пароля, удаление комнаты, quarantine).
   Ретенция — по `admin.audit_retention`, чистка в воркере.
6. **Ограничения v1:** нет impersonation, нет удаления пользователей (только деактивация),
   нет федеративных операций. Это осознанно: опасные операции добавляем после аудита.

## Уточнения реализации

| Что | Как |
|---|---|
| Аудит | успешное изменяющее действие пишется в транзакции самого действия (без записи действие откатывается); отказ или ошибка - отдельной записью. `details.result`: `ok` / `denied` / `not_found` / `error`, при отказе `details.reason` (`last_admin`, `self`, `not_found`, ...). Пароли, hash и токены в аудит не пишутся. Пишутся также `login`, `logout` и регистрация через shared secret (`actor = shared_secret`) |
| Блокировка комнаты | `PUT /rooms/{roomId}/block {"block": bool}`, `GET /rooms/{roomId}/block` -> `{"block", "user_id"}` (как в Synapse); `DELETE /rooms/{roomId}` без purge - блокировка. В заблокированной комнате пользователям запрещены join, invite, события и состояние; разрешены выход, kick и ban. Блокировка не зависит от существования комнаты и переживает purge |
| Purge | `DELETE /rooms/{roomId}?purge=true[&block=true]`: tombstone и leave локальным участникам, затем одной транзакцией удаление комнаты и связанных строк (`event_auth`, `transactions`, `account_data`, `receipts`, `destination_rooms`, PDU в `federation_outbox`) и аудит |
| Последний админ | снятие роли и деактивация админа сериализуются advisory-блокировкой; на сервере всегда остается активный админ (`403 Cannot remove the last admin`) |
| admin-токен | `POST /logout` отзывает текущий admin-токен; снятие роли отзывает admin-токены цели; устройство `ADMIN` не видно в `/devices` пользователя |

- Дополнительные UI endpoint-ы: whois, пользовательские media/pushers, room state,
  forward extremities, event reports (включая клиентскую жалобу), registration tokens CRUD,
  media protect/unprotect (safe_from_quarantine) и server notices. Состояние - migration 0053.
  Registration tokens пока не подключены к UIA `m.registration_token`; CRUD предназначен для
  совместимости synapse-admin UI.

## Альтернативы

- **Полная совместимость с `/_synapse/admin/v1`.** Плюс: готовые инструменты Synapse Admin UI.
  Минус: тащим чужой контракт и его исторические особенности, включая форматы, которые мы не
  хотим поддерживать. Отклонено: ADR-0001 — мы не обязаны сохранять admin-совместимость.
- **Admin через CS-API с флагом `is_admin`.** Минус: смешение ролей, повышенный риск утечки
  прав через пользовательские токены. Отклонено.

## Последствия

- Появляется отдельная поверхность атаки — включается только при `admin.enabled: true`.
- Нужны миграция `admin_audit`, роль `is_admin` в выдаче токенов и воркер ретенции.
- `docs/api-scope.md` §4 обновляется ссылкой на эту ADR.
- Реализация - отдельными изменениями: (1) аутентификация админа + аудит, (2) пользователи,
  (3) комнаты, (4) медиа.

## Открытые вопросы

- Формат `next_token`: непрозрачный base64 (как в `/sync`) или `offset`? Предлагаю непрозрачный.
- Нужен ли read-only admin-токен для мониторинга (только GET)? Предлагаю отдельный scope
  `admin:read` во втором срезе.

## Дополнение (05.12.2026): Synapse-совместимый Admin API

Альтернатива «полная совместимость с `/_synapse/admin`» пересмотрена по требованию эксплуатации:
при переезде с Synapse остаются его инструменты (synapse-admin, скрипты), и переписывать их под
`/_syngo/admin` никто не будет. Решение (принято владельцем проекта):

- **Оба контура.** `/_syngo/admin/v1` остается как есть: отдельный admin-токен, scope `admin`.
  Рядом работает `/_synapse/admin` в форматах Synapse 1.165.
- **Доступ как в Synapse.** Принимается access token пользователя с `is_admin`. Остальным -
  403 `M_FORBIDDEN` "You are not a server admin". Это осознанный отход от п.2 выше: без него
  инструменты Synapse не работают. Риск закрывается так:
  - выключатель `admin.synapse_api` (по умолчанию включен; от `admin.enabled` не зависит);
  - аудит: каждый изменяющий запрос пишется в `admin_audit` от имени админа с `details.api =
    "synapse"`.
- **Эндпоинты.** Набор из требований:
  - пользователи: v2 users, deactivate, login, joined_rooms, devices, override_ratelimit,
    shadow_ban;
  - комнаты: join, rooms (список, сводка, участники), make_room_admin, удаление v1/v2 и статус,
    purge_history;
  - медиа: медиа комнаты, quarantine, удаление, purge_media_cache, statistics/users/media;
  - server_version.
- **Задачи.** Фоновые задачи (удаление комнаты v2, purge истории) хранятся в `admin_tasks` и
  отдают статус по id, как `scheduled_tasks` Synapse.

Отличия от Synapse:

| Что | В syngo |
|---|---|
| `locked` | блокировки учетных записей нет: `locked: true` - 400 (locked-учетки из Synapse переносятся деактивированными) |
| `user_type` | только `bot` и `support` (типов из конфига Synapse нет) |
| гости | гостевых учетных записей нет: `is_guest` всегда `false`, параметр `guests` игнорируется |
| вход от имени (`/users/{id}/login`) | токен выдается на служебное устройство `ADMIN` пользователя, у Synapse - без устройства |
| `server_version` | версия syngo (`1.165.N`), база совместимости - Synapse 1.165 |
| `purge_history` | удаляются не-state события до точки, кроме событий текущего состояния; чужие - всегда, свои - при `delete_local_events` |
| `purge_media_cache` | чистит кеш чужих медиа (`media.is_remote`) без обращений с `before_ts` |
| shadow ban | как в Synapse: события (кроме входа и выхода), redaction, приглашения (и в `createRoom`) и набор текста «выполняются» без действия с задержкой 1-10 с, профиль не расходится по комнатам; отложенные события такого пользователя не отправляются |
