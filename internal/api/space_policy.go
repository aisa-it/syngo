package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/aisa-it/syngo/internal/config"
	"github.com/aisa-it/syngo/internal/core"
	"github.com/aisa-it/syngo/internal/store"
)

// spacePolicy - политика пространств ядра из секции space_policy конфига.
func spacePolicy(cfg config.SpacePolicy) core.SpacePolicy {
	return core.SpacePolicy{
		AllowedCreators:        cfg.AllowedCreators,
		BlockPersonalFavorites: cfg.BlockPersonalFavorites,
		FavoritesNames:         cfg.FavoritesNames,
		ForbiddenMessage:       cfg.ForbiddenMessage,
		FavoritesMessage:       cfg.FavoritesMessage,
	}
}

// userIsAdmin - флаг is_admin пользователя (обход политики пространств в
// createRoom, как в Synapse). Неизвестный пользователь - не админ.
func userIsAdmin(users *store.AuthStore) core.AdminChecker {
	return func(ctx context.Context, userID string) (bool, error) {
		user, err := users.UserByID(ctx, userID)
		if errors.Is(err, core.ErrNotFound) {
			return false, nil
		}

		if err != nil {
			return false, err
		}

		return user.IsAdmin && !user.Deactivated, nil
	}
}

// writeSpacePolicyError - отказ политики пространств: 403 M_FORBIDDEN с текстом
// из конфига. false - ошибка другая.
func writeSpacePolicyError(w http.ResponseWriter, err error) bool {
	var denied *core.SpacePolicyError
	if !errors.As(err, &denied) {
		return false
	}

	writeMatrixError(w, http.StatusForbidden, ErrCodeForbidden, denied.Message)

	return true
}
