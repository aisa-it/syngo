package core

import (
	"context"
	"encoding/json"
	"strings"
)

// SpacePolicy - политика создания пространств (комнат с creation_content.type
// m.space). Заменяет модуль Synapse space_policy.SpaceCreationPolicy, который
// подключался колбэком user_may_create_room. Обычные комнаты политика не трогает.
//
// Как в Synapse, политику проходит createRoom (админы сервера - без проверки:
// Synapse не зовет для них user_may_create_room) и замена комнаты /upgrade (для
// всех: Synapse зовет колбэк и для админов, а пространство при замене остается
// пространством).
type SpacePolicy struct {
	// AllowedCreators - кто может создавать пространства; пусто - все.
	AllowedCreators []string
	// BlockPersonalFavorites - запрет пространств с именем из FavoritesNames
	// (личные «Избранное»); действует и для AllowedCreators.
	BlockPersonalFavorites bool
	// FavoritesNames - запрещенные имена пространств: сравнение без учета
	// регистра и пробелов по краям.
	FavoritesNames []string
	// ForbiddenMessage - текст M_FORBIDDEN, когда создателя нет в AllowedCreators.
	ForbiddenMessage string
	// FavoritesMessage - текст M_FORBIDDEN для запрещенного имени.
	FavoritesMessage string
}

// Тексты отказа по умолчанию.
const (
	DefaultSpaceForbiddenMessage = "You are not allowed to create spaces"
	DefaultFavoritesMessage      = "Personal favorites spaces are not allowed"
)

// Active - политика что-то ограничивает.
func (p SpacePolicy) Active() bool {
	return len(p.AllowedCreators) > 0 || (p.BlockPersonalFavorites && len(p.FavoritesNames) > 0)
}

// SpacePolicyError - отказ политики пространств (403 M_FORBIDDEN с текстом из
// конфига).
type SpacePolicyError struct {
	Message string
}

func (e *SpacePolicyError) Error() string { return "core: space policy: " + e.Message }

// AdminChecker - является ли пользователь админом сервера.
type AdminChecker func(ctx context.Context, userID string) (bool, error)

// WithSpacePolicy включает политику создания пространств; isAdmin нужен для
// обхода политики админами в createRoom (nil - обхода нет).
func (s *RoomService) WithSpacePolicy(policy SpacePolicy, isAdmin AdminChecker) *RoomService {
	if !policy.Active() {
		return s
	}

	if policy.ForbiddenMessage == "" {
		policy.ForbiddenMessage = DefaultSpaceForbiddenMessage
	}

	if policy.FavoritesMessage == "" {
		policy.FavoritesMessage = DefaultFavoritesMessage
	}

	s.spacePolicy, s.isAdmin = &policy, isAdmin

	return s
}

// checkSpacePolicy - проверка политики пространств перед созданием комнаты.
func (s *RoomService) checkSpacePolicy(ctx context.Context, req *CreateRoomRequest) error {
	policy := s.spacePolicy
	if policy == nil || !isSpaceCreation(req.CreationExtras) {
		return nil
	}

	if !req.upgrade && s.isAdmin != nil {
		admin, err := s.isAdmin(ctx, req.Creator)
		if err != nil {
			return err
		}

		if admin {
			return nil
		}
	}

	if len(policy.AllowedCreators) > 0 && !containsString(policy.AllowedCreators, req.Creator) {
		return &SpacePolicyError{Message: policy.ForbiddenMessage}
	}

	if policy.BlockPersonalFavorites {
		for _, name := range spaceNames(req) {
			if matchesName(name, policy.FavoritesNames) {
				return &SpacePolicyError{Message: policy.FavoritesMessage}
			}
		}
	}

	return nil
}

// isSpaceCreation - creation_content.type = m.space.
func isSpaceCreation(extras map[string]any) bool {
	kind, _ := extras["type"].(string)

	return kind == "m.space"
}

// spaceNames - имена будущей комнаты: поле name createRoom и m.room.name из
// initial_state (замена комнаты переносит имя через initial_state).
func spaceNames(req *CreateRoomRequest) []string {
	var names []string

	if req.Name != "" {
		names = append(names, req.Name)
	}

	for _, st := range req.InitialState {
		if st.Type != "m.room.name" || st.StateKey != "" {
			continue
		}

		var content struct {
			Name string `json:"name"`
		}

		if json.Unmarshal(st.Content, &content) == nil && content.Name != "" {
			names = append(names, content.Name)
		}
	}

	return names
}

func matchesName(name string, candidates []string) bool {
	name = strings.TrimSpace(name)

	for _, candidate := range candidates {
		if strings.EqualFold(name, strings.TrimSpace(candidate)) {
			return true
		}
	}

	return false
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}

	return false
}
