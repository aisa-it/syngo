package core

import "errors"

// Типы Synapse-совместимого Admin API (/_synapse/admin): форматы и поля - как в
// Synapse 1.165 (synapse/rest/admin).

// ErrConflict - ресурс уже занят другим (409 M_UNKNOWN в Synapse, например
// внешний ID чужого пользователя).
var ErrConflict = errors.New("core: conflict")

// AdminUserInfo - пользователь в ответах Admin API.
type AdminUserInfo struct {
	UserID       string
	DisplayName  string
	AvatarURL    string
	UserType     string
	Admin        bool
	Deactivated  bool
	ShadowBanned bool
	Erased       bool
	// CreationTS - секунды (users.creation_ts Synapse).
	CreationTS int64
	// LastSeenTS - мс последней активности устройств (0 - не было).
	LastSeenTS  int64
	Threepids   []Threepid
	ExternalIDs []ExternalID
}

// Threepid - 3PID пользователя (email, msisdn).
type Threepid struct {
	Medium      string `json:"medium"`
	Address     string `json:"address"`
	AddedAt     int64  `json:"added_at"`
	ValidatedAt int64  `json:"validated_at"`
}

// ExternalID - привязка к учетной записи SSO.
type ExternalID struct {
	AuthProvider string `json:"auth_provider"`
	ExternalID   string `json:"external_id"`
}

// AdminUserFilter - параметры GET /_synapse/admin/v2/users.
type AdminUserFilter struct {
	From, Limit  int
	UserID, Name string
	// Deactivated, Admins - фильтр по флагу (nil - без фильтра).
	Deactivated, Admins *bool
	OrderBy             string
	Backwards           bool
}

// AdminUserFlags - флаги пользователя, которые меняет Admin API (nil - не менять).
type AdminUserFlags struct {
	ShadowBanned *bool
	UserType     *string
	Erased       *bool
}

// RatelimitOverride - свой лимит запросов пользователя (0/0 - без лимита).
type RatelimitOverride struct {
	MessagesPerSecond int64 `json:"messages_per_second"`
	BurstCount        int64 `json:"burst_count"`
}

// Unlimited - лимит снят (0 сообщений в секунду и 0 burst, как в Synapse).
func (o RatelimitOverride) Unlimited() bool {
	return o.MessagesPerSecond == 0 && o.BurstCount == 0
}

// AdminRoomInfo - комната в ответах Admin API (get_room_with_stats Synapse).
// Указатели - поля, которых может не быть в состоянии (в JSON - null).
type AdminRoomInfo struct {
	RoomID             string
	Name               *string
	CanonicalAlias     *string
	JoinedMembers      int64
	JoinedLocalMembers int64
	Version            string
	Creator            string
	Encryption         *string
	Federatable        bool
	Public             bool
	JoinRules          *string
	GuestAccess        *string
	HistoryVisibility  *string
	StateEvents        int64
	RoomType           *string
	Avatar             *string
	Topic              *string
	// Только в GET /rooms/{roomId}.
	JoinedLocalDevices int64
	Forgotten          bool
	Tombstoned         bool
	ReplacementRoom    *string
}

// AdminRoomFilter - параметры GET /_synapse/admin/v1/rooms.
type AdminRoomFilter struct {
	From, Limit int
	OrderBy     string
	Backwards   bool
	SearchTerm  string
	// Public, Empty - фильтры public_rooms и empty_rooms (nil - без фильтра).
	Public, Empty *bool
}

// Действия фоновых задач Admin API (имена scheduled_tasks Synapse).
const (
	AdminTaskShutdownRoom = "shutdown_and_purge_room"
	AdminTaskPurgeHistory = "purge_history"
)

// Статусы фоновых задач (TaskStatus Synapse).
const (
	AdminTaskScheduled = "scheduled"
	AdminTaskActive    = "active"
	AdminTaskComplete  = "complete"
	AdminTaskFailed    = "failed"
)

// AdminTask - фоновая задача Admin API: удаление комнаты или purge истории.
type AdminTask struct {
	ID, Action, RoomID, Status string
	Params                     map[string]any
	// Result - JSON результата (shutdown_room у удаления комнаты).
	Result    []byte
	Error     string
	CreatedTS int64
}

// MediaUsageFilter - параметры GET /_synapse/admin/v1/statistics/users/media.
type MediaUsageFilter struct {
	From, Limit int
	FromTS      int64
	UntilTS     *int64
	SearchTerm  string
	OrderBy     string
	Backwards   bool
}

// UserMediaUsage - число и объем загруженных пользователем медиа.
type UserMediaUsage struct {
	UserID      string
	DisplayName *string
	MediaCount  int64
	MediaLength int64
}
