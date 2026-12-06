# Synapse-совместимые утилиты

SYNGO поставляет один статический Go-бинарь `syngo-admin` для штатных операционных задач
Synapse. Python и установленный Synapse не нужны. Команды работают с HTTP API или PostgreSQL
SYNGO; не все внутренние возможности Synapse имеют смысл в нашей схеме.

Каноническая форма — `syngo-admin <команда>`. Для drop-in совместимости рядом создаются
относительные symlinks с upstream-именами; общий бинарь выбирает реализацию по `argv[0]`.

## Сборка

```bash
make build         # bin/syngod
make admin-tools   # bin/syngo-admin и upstream-совместимые symlinks
```

Production Docker image включает `syngo-admin` и ссылки в `/usr/local/bin/`. Например:

```bash
docker compose -f deploy/prod/docker-compose.yml exec syngod \
  register_new_matrix_user -k "$SYNGOD_REGISTRATION_SHARED_SECRET" -u admin -a http://127.0.0.1:8008
```

Секрет должен быть доступен команде через явный `-k`, environment или config; подстановка
`$SYNGOD_REGISTRATION_SHARED_SECRET` в shell на хосте и внутри контейнера — разные окружения.

## Таблица соответствия

| Synapse | SYNGO | Статус |
|---|---|---|
| `register_new_matrix_user` | `syngo-admin register-user` / symlink `register_new_matrix_user` | Готово: shared secret, `-c`/`-k`, интерактивный ввод, `--password-file`, `--exists-ok`, admin/no-admin |
| `hash_password` | `syngo-admin hash-password` / symlink `hash_password` | Готово: Argon2id по умолчанию; `--bcrypt` для Synapse-совместимого bcrypt |
| `generate_signing_key` | `syngo-admin generate-signing-key` / symlink `generate_signing_key` | Готово; дополнительно защищает существующий ключ и ставит mode `0600` |
| `export_signing_key` | `syngo-admin export-signing-key` / symlink `export_signing_key` | Готово: plain, `-x`, `--expiry-ts`, несколько файлов, stdin как `-` |
| `synapse_review_recent_signups` | `syngo-admin review-recent-signups` / symlink `synapse_review_recent_signups` | Готово для `created_at`, email, IP устройств и текущих join-комнат; см. ограничения ниже |
| `federation-keygen` | `federation-keygen` | Родной SYNGO CLI с явным `-version`, `-out`, `-force` остаётся доступен |
| `update_synapse_database` | `syngo-migrate` / `make migrate` | Используем существующие миграции SYNGO; upstream-имя не дублируется |
| `synapse_port_db` | — | Неприменимо: SYNGO поддерживает только PostgreSQL, SQLite-backend отсутствует |
| `synctl` | systemd / Docker Compose | Управление процессами SYNGO не требует отдельного аналога |
| `generate_config` | `config.example.yaml` + environment | Полный генератор Synapse-конфига не переносится: схемы конфигурации различаются |
| `generate_log_config` | `log.level`, `log.format` | Python logging config неприменим к SYNGO |

## Создание пользователей

```bash
# Явный секрет и URL; -a означает администратора.
register_new_matrix_user -k "$SYNGOD_REGISTRATION_SHARED_SECRET" \
  -u admin -a http://127.0.0.1:8008

# Пароль и shared secret не попадают в аргументы процесса.
register_new_matrix_user -c config.yaml -u alice --no-admin --password-file password.txt

# Идемпотентная подготовка: существующий пользователь не меняется, код выхода 0.
register_new_matrix_user -k "$SYNGOD_REGISTRATION_SHARED_SECRET" \
  -u alice --no-admin --exists-ok http://127.0.0.1:8008
```

Поддерживаются `auth.registration_shared_secret` SYNGO и legacy-поля Synapse
`registration_shared_secret` / `registration_shared_secret_path`. Несколько `-c` объединяются
shallow-merge слева направо. Environment `SYNGOD_REGISTRATION_SHARED_SECRET` имеет приоритет
над файлом; явный `-k` — над environment. URL берётся из positional-аргумента,
`server.public_baseurl`, `server.addr` или legacy client listener; иначе используется
`http://localhost:8008`.

`user_type` (`-t`, `--user_type`) не поддерживается shared-secret endpoint: команда завершается
ошибкой вместо молчаливого создания пользователя неправильного типа. Для typed users используйте
Synapse-совместимый Admin API, добавленный в `v1.165.11`.

## Хеширование паролей

```bash
# Рекомендуемый формат для ручной записи в SYNGO — Argon2id.
hash_password -c config.yaml

# Хеш для Synapse-совместимой записи с pepper и bcrypt_rounds из homeserver.yaml.
hash_password --bcrypt -c homeserver.yaml

# Неинтерактивно; stdout содержит только хеш.
printf '%s\n' "$PASSWORD" | hash_password > hash.txt
```

Для bcrypt выполняются NFKC-нормализация, добавление `password_config.pepper` (или
`auth.password_pepper`) и обрезка до 72 байт. Стоимость ограничена диапазоном 4–15:
SYNGO отклоняет более дорогие bcrypt-хеши при проверке. Для Argon2id используется тот же
`internal/auth` hasher, что и у сервера; pepper к новому Argon2id-хешу не добавляется.

## Ключи федерации

```bash
# Создать новый ключ (случайная версия a_XXXX).
generate_signing_key -o server.signing.key

# Печать публичного verify key.
export_signing_key server.signing.key

# Строка для old_signing_keys с явным сроком в миллисекундах.
export_signing_key -x --expiry-ts 1799999999000 server.signing.key
```

`generate_signing_key` не перезаписывает существующий файл без `--force`. Замена ключа меняет
идентичность сервера: старый публичный ключ нужно опубликовать через `old_signing_keys`.

## Обзор новых регистраций

```bash
synapse_review_recent_signups -c config.yaml --since 7d
synapse_review_recent_signups --dsn "$SYNGOD_DATABASE_DSN" --since 24h --only-users
```

По умолчанию выводятся ID, дата создания, подтверждённые email, известные IP устройств, число и первые три публичные
комнаты и число приватных комнат. Учитывается только текущее `join`-состояние из `room_state`.
Утилита не меняет БД. DSN берётся из `--dsn`, `SYNGOD_DATABASE_DSN` или `database.dsn`.

`-e/--exclude-emails` исключает пользователей с адресами из `user_threepids`. В текущей схеме
SYNGO нет appservice-признака пользователя, поэтому совместимый флаг `-a` принимается, но не меняет
результат. При появлении такого поля фильтр нужно реализовать отдельно.
