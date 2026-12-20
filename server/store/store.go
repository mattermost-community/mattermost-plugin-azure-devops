package store

import (
	"github.com/mattermost/mattermost-server/v5/model"
	"github.com/mattermost/mattermost-server/v5/plugin"
	"github.com/pkg/errors"

	"github.com/mattermost/mattermost-plugin-azure-devops/server/constants"
)

type KVStore interface {
	OAuthStore
	UserStore
	LinkStore
	SubscriptionStore
	DeleteUserTokenOnEncryptionSecretChange() error
}

type Store struct {
	api plugin.API

	testSeams *storeTestSeams
}

type storeTestSeams struct {
	loadFunc             func(string) ([]byte, error)
	storeFunc            func(string, []byte) error
	storeTTLFunc         func(string, []byte, int64) error
	deleteFunc           func(string) error
	storeJSONFunc        func(string, interface{}) error
	loadJSONFunc         func(string, interface{}) error
	atomicModifyFunc     func(string, func([]byte) ([]byte, error)) error
	getProjectFunc       func() (*ProjectList, error)
	getSubscriptionListFunc func() (*SubscriptionList, error)
	loadAzureDevopsUserIDFunc func(mattermostUserID string) (string, error)
}

func NewStore(api plugin.API) KVStore {
	return &Store{
		api: api,
	}
}

func (s *Store) Load(key string) ([]byte, error) {
	if s.testSeams != nil && s.testSeams.loadFunc != nil {
		return s.testSeams.loadFunc(key)
	}
	data, appErr := s.api.KVGet(key)
	if appErr != nil {
		return nil, errors.WithMessage(appErr, "failed plugin KVGet")
	}
	if data == nil {
		return nil, nil
	}
	return data, nil
}

func (s *Store) Store(key string, data []byte) error {
	if s.testSeams != nil && s.testSeams.storeFunc != nil {
		return s.testSeams.storeFunc(key, data)
	}
	if appErr := s.api.KVSet(key, data); appErr != nil {
		return errors.WithMessagef(appErr, "failed plugin KVSet %q", key)
	}
	return nil
}

func (s *Store) StoreTTL(key string, data []byte, ttlSeconds int64) error {
	if s.testSeams != nil && s.testSeams.storeTTLFunc != nil {
		return s.testSeams.storeTTLFunc(key, data, ttlSeconds)
	}
	appErr := s.api.KVSetWithExpiry(key, data, ttlSeconds)
	if appErr != nil {
		return errors.WithMessagef(appErr, "failed plugin KVSet (ttl: %vs) %q", ttlSeconds, key)
	}
	return nil
}

func (s *Store) StoreWithOptions(key string, value []byte, opts model.PluginKVSetOptions) (bool, error) {
	success, appErr := s.api.KVSetWithOptions(key, value, opts)
	if appErr != nil {
		return false, errors.WithMessagef(appErr, "failed plugin KVSet (ttl: %vs) %q", opts.ExpireInSeconds, key)
	}
	return success, nil
}

func (s *Store) Delete(key string) error {
	if s.testSeams != nil && s.testSeams.deleteFunc != nil {
		return s.testSeams.deleteFunc(key)
	}
	appErr := s.api.KVDelete(key)
	if appErr != nil {
		return errors.WithMessagef(appErr, "failed plugin KVDelete %q", key)
	}
	return nil
}

func (s *Store) DeleteUserTokenOnEncryptionSecretChange() error {
	page := 0
	for {
		kvList, err := s.api.KVList(page, constants.UsersPerPage)
		if err != nil {
			return err
		}
		if len(kvList) == 0 {
			return nil
		}

		// isUserDeleted flag is used to check the condition for increasing the page number.
		// If a key is deleted, the keys present in the list after the deleted key fills up the index of the deleted key by taking that position.
		// If a key is deleted we don't increase the page number, else we increase it by 1.
		isUserDeleted := false
		for _, key := range kvList {
			if userID, isValidUserKey := IsValidUserKey(key); isValidUserKey {
				isUserDeleted = true
				if err := s.Delete(key); err != nil {
					return err
				}
				s.api.PublishWebSocketEvent(
					constants.WSEventDisconnect,
					nil,
					&model.WebsocketBroadcast{UserId: userID},
				)
			}
		}

		if !isUserDeleted {
			page++
		}
	}
}
