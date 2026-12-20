package store

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mattermost/mattermost-plugin-azure-devops/server/serializers"
)

func TestNewSubscriptionListt(t *testing.T) {
	for _, testCase := range []struct {
		description string
	}{
		{
			description: "NewSubscriptionList: valid",
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			resp := NewSubscriptionList()
			assert.NotNil(t, resp)
		})
	}
}

func TestStoreSubscriptionAtomicModify(t *testing.T) {
	origSubscriptionListFromJSON := subscriptionListFromJSONFunc
	origMarshal := jsonMarshalFunc
	defer func() {
		subscriptionListFromJSONFunc = origSubscriptionListFromJSON
		jsonMarshalFunc = origMarshal
	}()

	subscriptionList := NewSubscriptionList()
	subscriptionList.AddSubscription("mockMattermostUserId", &serializers.SubscriptionDetails{
		OrganizationName: "mockOrganization",
		ProjectID:        "mockProjectID",
		ProjectName:      "mockProject",
		EventType:        "mockEventType",
		ChannelID:        "mockChannelID",
		ChannelName:      "mockChannelName",
		SubscriptionID:   "mockSubscriptionID",
	})
	for _, testCase := range []struct {
		description              string
		marshalError             error
		subscriptionListFromJSON error
	}{
		{
			description: "StoreSubscriptionAtomicModify: subscription is added successfully",
		},
		{
			description:  "StoreSubscriptionAtomicModify: marshaling gives error",
			marshalError: errors.New("mockError"),
		},
		{
			description:              "StoreSubscriptionAtomicModify: SubscriptionListFromJSON gives error",
			subscriptionListFromJSON: errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			subscriptionListFromJSONFunc = func([]byte) (*SubscriptionList, error) {
				return subscriptionList, testCase.subscriptionListFromJSON
			}
			jsonMarshalFunc = func(interface{}) ([]byte, error) {
				return []byte{}, testCase.marshalError
			}
			resp, err := storeSubscriptionAtomicModify(&serializers.SubscriptionDetails{}, []byte{})

			if testCase.marshalError != nil || testCase.subscriptionListFromJSON != nil {
				assert.NotNil(t, err)
				assert.Nil(t, resp)
				return
			}

			assert.Nil(t, err)
			assert.NotNil(t, resp)
		})
	}
}

func TestStoreSubscription(t *testing.T) {
	origGetSubscriptionListMapKey := getSubscriptionListMapKeyFunc
	defer func() { getSubscriptionListMapKeyFunc = origGetSubscriptionListMapKey }()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "StoreSubscription: subscription is stored successfully",
		},
		{
			description: "StoreSubscription: subscription is not stored successfully",
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getSubscriptionListMapKeyFunc = func() string {
				return "mockSubscriptionKey"
			}
			s.testSeams.atomicModifyFunc = func(string, func([]byte) ([]byte, error)) error {
				return testCase.err
			}

			err := s.StoreSubscription(&serializers.SubscriptionDetails{})

			if testCase.err != nil {
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}

func TestAddSubscription(t *testing.T) {
	subscriptionList := NewSubscriptionList()
	for _, testCase := range []struct {
		description string
	}{
		{
			description: "AddSubscription: subscription is added successfully",
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			subscriptionList.AddSubscription("mockMattermostUserId", &serializers.SubscriptionDetails{
				OrganizationName: "mockOrganization",
				ProjectID:        "mockProjectID",
				ProjectName:      "mockProject",
				EventType:        "mockEventType",
				ChannelID:        "mockChannelID",
				ChannelName:      "mockChannelName",
				SubscriptionID:   "mockSubscriptionID",
			})
		})
	}
}

func TestGetSubscriptionList(t *testing.T) {
	origGetSubscriptionListMapKey := getSubscriptionListMapKeyFunc
	origSubscriptionListFromJSON := subscriptionListFromJSONFunc
	defer func() {
		getSubscriptionListMapKeyFunc = origGetSubscriptionListMapKey
		subscriptionListFromJSONFunc = origSubscriptionListFromJSON
	}()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description           string
		err                   error
		subscriptionListError error
	}{
		{
			description: "GetSubscriptionList: subscriptions are fetched successfully",
		},
		{
			description: "GetSubscriptionList: 'Load' gives error",
			err:         errors.New("mockError"),
		},
		{
			description:           "GetSubscriptionList: subscriptions are not fetched successfully",
			subscriptionListError: errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getSubscriptionListMapKeyFunc = func() string {
				return "mockMattermostUserID"
			}
			subscriptionListFromJSONFunc = func([]byte) (*SubscriptionList, error) {
				return &SubscriptionList{}, testCase.subscriptionListError
			}
			s.testSeams.loadFunc = func(string) ([]byte, error) {
				return []byte("mockState"), testCase.err
			}

			subscriptionList, err := s.GetSubscriptionList()

			if testCase.err != nil || testCase.subscriptionListError != nil {
				assert.Nil(t, subscriptionList)
				assert.NotNil(t, err)
				return
			}

			assert.NotNil(t, subscriptionList)
			assert.Nil(t, err)
		})
	}
}

func TestGetAllSubscriptions(t *testing.T) {
	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "GetAllSubscriptions: subscriptions are fetched successfully",
		},
		{
			description: "GetAllSubscriptions: subscriptions are not fetched successfully",
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			s.testSeams.getSubscriptionListFunc = func() (*SubscriptionList, error) {
				return &SubscriptionList{}, testCase.err
			}

			subscriptionList, err := s.GetAllSubscriptions("mockMattermostUserID")

			if testCase.err != nil {
				assert.Nil(t, subscriptionList)
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}

func TestDeleteSubscriptionAtomicModify(t *testing.T) {
	origSubscriptionListFromJSON := subscriptionListFromJSONFunc
	origMarshal := jsonMarshalFunc
	defer func() {
		subscriptionListFromJSONFunc = origSubscriptionListFromJSON
		jsonMarshalFunc = origMarshal
	}()

	subscriptionList := NewSubscriptionList()
	subscriptionList.AddSubscription("mockMattermostUserId", &serializers.SubscriptionDetails{
		OrganizationName: "mockOrganization",
		ProjectID:        "mockProjectID",
		ProjectName:      "mockProject",
		EventType:        "mockEventType",
		ChannelID:        "mockChannelID",
		ChannelName:      "mockChannelName",
		SubscriptionID:   "mockSubscriptionID",
	})
	for _, testCase := range []struct {
		description              string
		marshalError             error
		subscriptionListFromJSON error
	}{
		{
			description: "DeleteSubscriptionAtomicModify: subscription is added successfully",
		},
		{
			description:  "DeleteSubscriptionAtomicModify: marshaling gives error",
			marshalError: errors.New("mockError"),
		},
		{
			description:              "DeleteSubscriptionAtomicModify: SubscriptionListFromJSON gives error",
			subscriptionListFromJSON: errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			subscriptionListFromJSONFunc = func([]byte) (*SubscriptionList, error) {
				return subscriptionList, testCase.subscriptionListFromJSON
			}
			jsonMarshalFunc = func(interface{}) ([]byte, error) {
				return []byte{}, testCase.marshalError
			}
			resp, err := deleteSubscriptionAtomicModify(&serializers.SubscriptionDetails{}, []byte{})

			if testCase.marshalError != nil || testCase.subscriptionListFromJSON != nil {
				assert.NotNil(t, err)
				assert.Nil(t, resp)
				return
			}

			assert.Nil(t, err)
			assert.NotNil(t, resp)
		})
	}
}

func TestDeleteSubscription(t *testing.T) {
	origGetSubscriptionListMapKey := getSubscriptionListMapKeyFunc
	defer func() { getSubscriptionListMapKeyFunc = origGetSubscriptionListMapKey }()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "DeleteSubscription: subscription is deleted successfully",
		},
		{
			description: "DeleteSubscription: subscription is not deleted successfully",
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getSubscriptionListMapKeyFunc = func() string {
				return "mockSubscriotioKey"
			}
			s.testSeams.atomicModifyFunc = func(string, func([]byte) ([]byte, error)) error {
				return testCase.err
			}

			err := s.DeleteSubscription(&serializers.SubscriptionDetails{})

			if testCase.err != nil {
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}

func TestDeleteSubscriptionByKey(t *testing.T) {
	subscriptionList := NewSubscriptionList()
	subscriptionList.AddSubscription("mockMattermostUserID", &serializers.SubscriptionDetails{
		ProjectName: "mockProjectName",
		ChannelID:   "mockChannelID",
		EventType:   "mockEventType",
	})
	for _, testCase := range []struct {
		description string
	}{
		{
			description: "DeleteSubscriptionByKey: subscription is deleted successfully",
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			subscriptionList.DeleteSubscriptionByKey("mockMattermostUserID", "mockMattermostUserID_mockProjectName_mockChannelID_mockEventType")
		})
	}
}

func TestSubscriptionListFromJSON(t *testing.T) {
	origUnmarshal := jsonUnmarshalFunc
	defer func() { jsonUnmarshalFunc = origUnmarshal }()

	for _, testCase := range []struct {
		description string
		bytes       []byte
		err         error
	}{
		{
			description: "SubscriptionListFromJSON: valid",
			bytes:       make([]byte, 0),
		},
		{
			description: "SubscriptionListFromJSON: unmarshaling gives error",
			bytes:       make([]byte, 10),
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			jsonUnmarshalFunc = func([]byte, interface{}) error {
				return testCase.err
			}

			resp, err := SubscriptionListFromJSON(testCase.bytes)

			if testCase.err != nil {
				assert.Nil(t, resp)
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}
