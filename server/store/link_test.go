package store

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mattermost/mattermost-plugin-azure-devops/server/serializers"
)

func TestNewProjectList(t *testing.T) {
	for _, testCase := range []struct {
		description string
	}{
		{
			description: "NewProjectList: valid",
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			resp := NewProjectList()
			assert.NotNil(t, resp)
		})
	}
}

func TestStoreProjectAtomicModify(t *testing.T) {
	origProjectListFromJSON := projectListFromJSONFunc
	origMarshal := jsonMarshalFunc
	defer func() {
		projectListFromJSONFunc = origProjectListFromJSON
		jsonMarshalFunc = origMarshal
	}()

	projectList := NewProjectList()
	projectList.AddProject("mockMattermostUserId", &serializers.ProjectDetails{
		OrganizationName: "mockOrganization",
		ProjectID:        "mockProjectID",
		ProjectName:      "mockProject",
	})
	for _, testCase := range []struct {
		description         string
		marshalError        error
		projectListFromJSON error
	}{
		{
			description: "StoreProjectAtomicModify: project is added successfully",
		},
		{
			description:  "StoreProjectAtomicModify: marshaling gives error",
			marshalError: errors.New("mockError"),
		},
		{
			description:         "StoreProjectAtomicModify: ProjectListFromJSON gives error",
			projectListFromJSON: errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			projectListFromJSONFunc = func([]byte) (*ProjectList, error) {
				return projectList, testCase.projectListFromJSON
			}
			jsonMarshalFunc = func(interface{}) ([]byte, error) {
				return []byte{}, testCase.marshalError
			}
			resp, err := storeProjectAtomicModify(&serializers.ProjectDetails{}, []byte{})

			if testCase.marshalError != nil || testCase.projectListFromJSON != nil {
				assert.NotNil(t, err)
				assert.Nil(t, resp)
				return
			}

			assert.Nil(t, err)
			assert.NotNil(t, resp)
		})
	}
}

func TestStoreProject(t *testing.T) {
	origGetProjectListMapKey := getProjectListMapKeyFunc
	origProjectListFromJSON := projectListFromJSONFunc
	defer func() {
		getProjectListMapKeyFunc = origGetProjectListMapKey
		projectListFromJSONFunc = origProjectListFromJSON
	}()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "StoreProject: project is stored successfully",
		},
		{
			description: "StoreProject: project is not stored successfully",
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getProjectListMapKeyFunc = func() string {
				return "mockProjectKey"
			}
			projectListFromJSONFunc = func([]byte) (*ProjectList, error) {
				return &ProjectList{}, nil
			}
			s.testSeams.atomicModifyFunc = func(string, func([]byte) ([]byte, error)) error {
				return testCase.err
			}

			err := s.StoreProject(&serializers.ProjectDetails{})

			if testCase.err != nil {
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}

func TestAddProject(t *testing.T) {
	origGetProjectKey := getProjectKeyFunc
	defer func() { getProjectKeyFunc = origGetProjectKey }()

	projectList := NewProjectList()
	for _, testCase := range []struct {
		description string
	}{
		{
			description: "AddProject: project is added successfully",
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getProjectKeyFunc = func(string, string) string {
				return "mockMattermostUserID"
			}

			projectList.AddProject("mockMattermostUserId", &serializers.ProjectDetails{
				OrganizationName: "mockOrganization",
				ProjectID:        "mockProjectID",
				ProjectName:      "mockProject",
			})
		})
	}
}

func TestGetProjects(t *testing.T) {
	origGetProjectListMapKey := getProjectListMapKeyFunc
	origProjectListFromJSON := projectListFromJSONFunc
	defer func() {
		getProjectListMapKeyFunc = origGetProjectListMapKey
		projectListFromJSONFunc = origProjectListFromJSON
	}()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description      string
		err              error
		projectListError error
	}{
		{
			description: "GetProjects: projects are fetched successfully",
		},
		{
			description: "GetProjects: 'Load' gives error",
			err:         errors.New("mockError"),
		},
		{
			description:      "GetProjects: projects are not fetched successfully",
			projectListError: errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getProjectListMapKeyFunc = func() string {
				return "mockMattermostUserID"
			}
			projectListFromJSONFunc = func([]byte) (*ProjectList, error) {
				return &ProjectList{}, testCase.projectListError
			}
			s.testSeams.loadFunc = func(string) ([]byte, error) {
				return []byte("mockState"), testCase.err
			}

			projectList, err := s.GetProject()

			if testCase.err != nil || testCase.projectListError != nil {
				assert.Nil(t, projectList)
				assert.NotNil(t, err)
				return
			}

			assert.NotNil(t, projectList)
			assert.Nil(t, err)
		})
	}
}

func TestGetAllProjects(t *testing.T) {
	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "GetAllProjects: projects are fetched successfully",
		},
		{
			description: "GetAllProjects: projects are not fetched successfully",
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			s.testSeams.getProjectFunc = func() (*ProjectList, error) {
				return &ProjectList{}, testCase.err
			}

			projectList, err := s.GetAllProjects("mockMattermostUserID")

			if testCase.err != nil {
				assert.Nil(t, projectList)
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}

func TestDeleteProjectAtomicModify(t *testing.T) {
	origProjectListFromJSON := projectListFromJSONFunc
	origMarshal := jsonMarshalFunc
	origGetProjectKey := getProjectKeyFunc
	origGetProjectListMapKey := getProjectListMapKeyFunc
	defer func() {
		projectListFromJSONFunc = origProjectListFromJSON
		jsonMarshalFunc = origMarshal
		getProjectKeyFunc = origGetProjectKey
		getProjectListMapKeyFunc = origGetProjectListMapKey
	}()

	projectList := NewProjectList()
	projectList.AddProject("mockMattermostUserId", &serializers.ProjectDetails{
		OrganizationName: "mockOrganization",
		ProjectID:        "mockProjectID",
		ProjectName:      "mockProject",
	})
	for _, testCase := range []struct {
		description         string
		marshalError        error
		projectListFromJSON error
	}{
		{
			description: "DeleteProjectAtomicModify: project is added successfully",
		},
		{
			description:  "DeleteProjectAtomicModify: marshaling gives error",
			marshalError: errors.New("mockError"),
		},
		{
			description:         "DeleteProjectAtomicModify: ProjectListFromJSON gives error",
			projectListFromJSON: errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getProjectKeyFunc = func(string, string) string {
				return "mockProjectKey"
			}
			getProjectListMapKeyFunc = func() string {
				return "mockMattermostUserID"
			}
			projectListFromJSONFunc = func([]byte) (*ProjectList, error) {
				return projectList, testCase.projectListFromJSON
			}
			jsonMarshalFunc = func(interface{}) ([]byte, error) {
				return []byte{}, testCase.marshalError
			}
			resp, err := deleteProjectAtomicModify(&serializers.ProjectDetails{}, []byte{})

			if testCase.marshalError != nil || testCase.projectListFromJSON != nil {
				assert.NotNil(t, err)
				assert.Nil(t, resp)
				return
			}

			assert.Nil(t, err)
			assert.NotNil(t, resp)
		})
	}
}

func TestDeleteProject(t *testing.T) {
	origGetProjectListMapKey := getProjectListMapKeyFunc
	defer func() { getProjectListMapKeyFunc = origGetProjectListMapKey }()

	s := &Store{testSeams: &storeTestSeams{}}
	for _, testCase := range []struct {
		description string
		err         error
	}{
		{
			description: "DeleteProject: project is deleted successfully",
		},
		{
			description: "DeleteProject: project is not deleted successfully",
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			getProjectListMapKeyFunc = func() string {
				return "mockProjectKey"
			}
			s.testSeams.atomicModifyFunc = func(string, func([]byte) ([]byte, error)) error {
				return testCase.err
			}

			err := s.DeleteProject(&serializers.ProjectDetails{})

			if testCase.err != nil {
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}

func TestDeleteProjectByKey(t *testing.T) {
	projectList := NewProjectList()
	projectList.AddProject("mockMattermostUserId", &serializers.ProjectDetails{
		ProjectID: "mockProjectID",
	})
	for _, testCase := range []struct {
		description string
	}{
		{
			description: "DeleteProjectByKey: project is deleted successfully",
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			projectList.DeleteProjectByKey("mockMattermostUserId", "mockProjectID_mockMattermostUserId")
		})
	}
}

func TestProjectListFromJSON(t *testing.T) {
	origUnmarshal := jsonUnmarshalFunc
	defer func() { jsonUnmarshalFunc = origUnmarshal }()

	for _, testCase := range []struct {
		description string
		bytes       []byte
		err         error
	}{
		{
			description: "NewProjectList: valid",
			bytes:       make([]byte, 0),
		},
		{
			description: "NewProjectList: unmarshaling gives error",
			bytes:       make([]byte, 10),
			err:         errors.New("mockError"),
		},
	} {
		t.Run(testCase.description, func(t *testing.T) {
			jsonUnmarshalFunc = func([]byte, interface{}) error {
				return testCase.err
			}

			resp, err := ProjectListFromJSON(testCase.bytes)

			if testCase.err != nil {
				assert.Nil(t, resp)
				assert.NotNil(t, err)
				return
			}

			assert.Nil(t, err)
		})
	}
}
