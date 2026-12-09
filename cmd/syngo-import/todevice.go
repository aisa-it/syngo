package main

import (
	"encoding/json"
	"fmt"
)

// toDeviceHash - хеш доставки (получатель, устройство, тип, отправитель, content),
// $1..$5 - те же параметры, что у вставки.
const toDeviceHash = `SELECT sha256(convert_to(
	jsonb_build_array($1::text, $2::text, $3::text, $4::text, $5::jsonb)::text, 'UTF8')) AS hash`

// toDeviceByStreamID - доставка из дампа с исходным stream_id ($6): точный ID
// имеет приоритет; при переходе со старого экспорта каждая ранее учтенная копия
// может получить исходный ID лишь один раз; иначе - новая строка device_inbox.
// Один запрос без чтения device_inbox (раньше - пять обращений к БД и отдельная
// транзакция на каждую строку, 253 записи/с).
const toDeviceByStreamID = `
	WITH h AS (` + toDeviceHash + `), known AS (
		SELECT 1 FROM synapse_inbox_imports WHERE user_id = $1 AND device_id = $2 AND source_stream_id = $6
	), linked AS (
		UPDATE synapse_inbox_imports SET source_stream_id = $6
		WHERE NOT EXISTS (SELECT 1 FROM known) AND inbox_id = (
			SELECT inbox_id FROM synapse_inbox_imports
			WHERE source_stream_id IS NULL AND message_hash = (SELECT hash FROM h)
			ORDER BY inbox_id LIMIT 1)
		RETURNING 1
	), queued AS (
		INSERT INTO device_inbox (user_id, device_id, event_type, sender, content)
		SELECT $1, $2, $3, $4, $5::jsonb
		WHERE NOT EXISTS (SELECT 1 FROM known) AND NOT EXISTS (SELECT 1 FROM linked)
		RETURNING id
	)
	INSERT INTO synapse_inbox_imports (inbox_id, user_id, device_id, source_stream_id, message_hash)
	SELECT queued.id, $1, $2, $6, h.hash FROM queued, h`

// toDeviceLegacy - доставка из старого дампа без stream_id: одинаковые строки
// различаются только порядковым номером в снимке ($6). Строка, оставшаяся от
// предыдущей версии импортера, привязывается один раз.
const toDeviceLegacy = `
	WITH h AS (` + toDeviceHash + `), seen AS (
		SELECT 1 FROM synapse_inbox_imports WHERE message_hash = (SELECT hash FROM h)
		ORDER BY inbox_id LIMIT 1 OFFSET $6
	), pending AS (
		SELECT i.id FROM device_inbox i
		WHERE NOT EXISTS (SELECT 1 FROM seen) AND i.user_id = $1 AND i.device_id = $2
		  AND i.event_type = $3 AND i.sender = $4 AND i.content = $5::jsonb
		  AND NOT EXISTS (SELECT 1 FROM synapse_inbox_imports WHERE inbox_id = i.id)
		ORDER BY i.id LIMIT 1
	), queued AS (
		INSERT INTO device_inbox (user_id, device_id, event_type, sender, content)
		SELECT $1, $2, $3, $4, $5::jsonb
		WHERE NOT EXISTS (SELECT 1 FROM seen) AND NOT EXISTS (SELECT 1 FROM pending)
		RETURNING id
	)
	INSERT INTO synapse_inbox_imports (inbox_id, user_id, device_id, source_stream_id, message_hash)
	SELECT d.id, $1, $2, NULL, h.hash FROM (SELECT id FROM pending UNION ALL SELECT id FROM queued) AS d, h`

// importToDevice сохраняет каждую доставку Synapse один раз. Сервер назначает
// собственный stream_ordering для /sync, а исходный stream_id служит для повторов.
// Оба формата могут импортироваться одновременно: пачка берет advisory-блокировку
// на получателя (writeUserOps), и следующая команда видит результат предшественника.
func (im *importer) importToDevice(record *dumpRecord) error {
	var message struct {
		Type    string          `json:"type"`
		Sender  string          `json:"sender"`
		Content json.RawMessage `json:"content"`
	}

	if err := json.Unmarshal(record.Message, &message); err != nil {
		return fmt.Errorf("to_device: некорректное сообщение: %w", err)
	}

	if message.Type == "" {
		return fmt.Errorf("to_device: отсутствует тип сообщения")
	}

	content := rawJSON(message.Content)
	im.staged.inboxUser, im.staged.inboxDevice = record.UserID, record.DeviceID

	if record.SourceStreamID != nil {
		return im.queue(toDeviceByStreamID,
			record.UserID, record.DeviceID, message.Type, message.Sender, content, *record.SourceStreamID)
	}

	// Порядковый номер считается при постановке в пачку и хранится в аргументах:
	// повтор пачки по одной записи использует тот же номер. Ключ - те же поля, что
	// у хеша (content в дампе - текст jsonb из Synapse, одинаковые совпадают побайтно).
	key, _ := json.Marshal([]string{record.UserID, record.DeviceID, message.Type, message.Sender, content})

	if im.legacyInboxOccurrences == nil {
		im.legacyInboxOccurrences = make(map[string]int64)
	}

	offset := im.legacyInboxOccurrences[string(key)]
	im.legacyInboxOccurrences[string(key)]++

	return im.queue(toDeviceLegacy, record.UserID, record.DeviceID, message.Type, message.Sender, content, offset)
}
