package store

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStoreOAuthState(t *testing.T) {
	origGetOAuthKey := getOAuthKeyFunc
	defer func() { getOAuthKeyFunc = origGetOAuthKey }()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "StoreOAuthState: oAuth state is stored successfully",
		},
		{
			description: "StoreOAuthState: oAuth state is not stored successfully",
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getOAuthKeyFunc = func(string) string {
				return "mockMattermostUserID"
			}
			s.testSeams.storeTTLFunc = func(string, []byte, int64) error {
				return testCase.err
			}

			err := s.StoreOAuthState("mockMattermostUserID", "mockState")

			if testCase.err != nil {
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}

func TestVerifyOAuthState(t *testing.T) {
	origGetOAuthKey := getOAuthKeyFunc
	defer func() { getOAuthKeyFunc = origGetOAuthKey }()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "VerifyOAuthState: oAuth state is verified successfully",
		},
		{
			description: "VerifyOAuthState: oAuth state is not verified successfully",
			err:         errors.New("mockError"),
		},
		{
			description: "VerifyOAuthState: oAuth state is not found",
			err:         ErrNotFound,
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getOAuthKeyFunc = func(string) string {
				return "mockMattermostUserID"
			}
			s.testSeams.loadFunc = func(string) ([]byte, error) {
				return []byte("mockState"), testCase.err
			}

			err := s.VerifyOAuthState("mockMattermostUserID", "mockState")

			if testCase.err != nil {
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}
