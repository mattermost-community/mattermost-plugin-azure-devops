package store

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mattermost/mattermost-plugin-azure-devops/server/serializers"
	"github.com/mattermost/mattermost-plugin-azure-devops/server/testutils"
)

func TestStoreUser(t *testing.T) {
	origGetAzureDevopsUserKey := getAzureDevopsUserKeyFunc
	origGetOAuthKey := getOAuthKeyFunc
	defer func() {
		getAzureDevopsUserKeyFunc = origGetAzureDevopsUserKey
		getOAuthKeyFunc = origGetOAuthKey
	}()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "StoreUser: user is stored successfully",
		},
		{
			description: "StoreUser: user is not stored successfully",
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getAzureDevopsUserKeyFunc = func(string) string {
				return testutils.MockAzureDevopsUserID
			}
			getOAuthKeyFunc = func(string) string {
				return "mockMattermostUserID"
			}
			s.testSeams.storeJSONFunc = func(string, interface{}) error {
				return testCase.err
			}
			s.testSeams.storeFunc = func(string, []byte) error {
				return testCase.err
			}

			err := s.StoreAzureDevopsUserDetailsWithMattermostUserID(&serializers.User{})

			if testCase.err != nil {
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}

func TestLoadUser(t *testing.T) {
	origGetOAuthKey := getOAuthKeyFunc
	defer func() { getOAuthKeyFunc = origGetOAuthKey }()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "LoadUser: user is loaded successfully",
		},
		{
			description: "LoadUser: user is not loaded successfully",
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getOAuthKeyFunc = func(string) string {
				return "mockMattermostUserID"
			}
			s.testSeams.loadJSONFunc = func(string, interface{}) error {
				return testCase.err
			}

			user, err := s.LoadAzureDevopsUserDetails(testutils.MockAzureDevopsUserID)

			if testCase.err != nil {
				assert.NotNil(t, err)
				assert.Nil(t, user)
				return
			}

			assert.Nil(t, err)
			assert.NotNil(t, user)
		})
	}
}

func TestDeleteUser(t *testing.T) {
	origGetAzureDevopsUserKey := getAzureDevopsUserKeyFunc
	origGetOAuthKey := getOAuthKeyFunc
	defer func() {
		getAzureDevopsUserKeyFunc = origGetAzureDevopsUserKey
		getOAuthKeyFunc = origGetOAuthKey
	}()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "DeleteUser: user is deleted successfully",
		},
		{
			description: "DeleteUser: user is not deleted successfully",
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getAzureDevopsUserKeyFunc = func(string) string {
				return testutils.MockAzureDevopsUserID
			}
			getOAuthKeyFunc = func(string) string {
				return "mockMattermostUserID"
			}
			s.testSeams.loadAzureDevopsUserIDFunc = func(string) (string, error) {
				return testutils.MockAzureDevopsUserID, testCase.err
			}
			s.testSeams.deleteFunc = func(string) error {
				return testCase.err
			}

			isDeleted, err := s.DeleteUser("mockMattermostUserID")

			if testCase.err != nil {
				assert.NotNil(t, err)
				assert.Equal(t, false, isDeleted)
				return
			}

			assert.Nil(t, err)
			assert.Equal(t, true, isDeleted)
		})
	}
}
