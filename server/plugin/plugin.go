package plugin

import (
	"net/http"
	"net/url"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"

	"github.com/gorilla/mux"
	"github.com/pkg/errors"

	"github.com/mattermost/mattermost-server/v5/model"
	"github.com/mattermost/mattermost-server/v5/plugin"

	"github.com/mattermost/mattermost-plugin-azure-devops/server/config"
	"github.com/mattermost/mattermost-plugin-azure-devops/server/constants"
	"github.com/mattermost/mattermost-plugin-azure-devops/server/serializers"
	"github.com/mattermost/mattermost-plugin-azure-devops/server/store"
)

// isLinkPresentFunc is a seam for IsLinkPresent, allowing tests to simulate link detection without monkey-patching.
var isLinkPresentFunc func(msg string, regex string) ([]string, string, bool)

// Plugin implements the interface expected by the Mattermost server to communicate between the server and plugin processes.
type Plugin struct {
	plugin.MattermostPlugin

	Client Client

	// configurationLock synchronizes access to the configuration.
	configurationLock sync.RWMutex

	// configuration is the active plugin configuration. Consult getConfiguration and
	// setConfiguration for usage.
	configuration *config.Configuration
	router        *mux.Router
	Store         store.KVStore

	// user ID of the bot account
	botUserID string

	// testSeams allow overriding Plugin behavior in tests without monkey-patching.
	testSeams *pluginTestSeams
}

type pluginTestSeams struct {
	isLinkPresentFunc                 func(msg string, regex string) ([]string, string, bool)
	isProjectLinkedFunc                  func(*Plugin, []serializers.ProjectDetails, serializers.ProjectDetails) (*serializers.ProjectDetails, bool)
	isSubscriptionPresentFunc            func(*Plugin, []*serializers.SubscriptionDetails, *serializers.SubscriptionDetails) (*serializers.SubscriptionDetails, bool)
	checkValidChannelForSubscriptionFunc func(*Plugin, string, string) (int, error)
	getSubscriptionsForAccessibleFunc    func(*Plugin, []*serializers.SubscriptionDetails, string, string, string) ([]*serializers.SubscriptionDetails, error)
	verifySubscriptionWebhookSecretFunc  func(*Plugin, string, string) (string, int, error)
	updatePipelineRunApprovalPostFunc    func(*Plugin, []*serializers.ApprovalStep, int, string, string, string) error
	updatePipelineReleaseApprovalPostFunc func(*Plugin, string, string, string) error
	dmFunc                               func(*Plugin, string, string, bool, ...interface{}) (string, error)
	addAuthorizationFunc                 func(*Plugin, *http.Request, string) error
	isAccessTokenExpiredFunc             func(*Plugin, string) (bool, string)
	refreshOAuthTokenFunc                func(*Plugin, string, string) error
	mattermostUserAlreadyConnectedFunc   func(*Plugin, string) bool
	parseSubscriptionsToCommandResponseFunc func(*Plugin, []*serializers.SubscriptionDetails, string, string, string, string, string) string
	generateOAuthConnectURLFunc          func(*Plugin, string) string
	closeBrowserWindowFunc               func(*Plugin, http.ResponseWriter)
	generateOAuthTokenFunc               func(*Plugin, string, string, string) error
	getSiteURLFunc                       func(*Plugin) string
	getPluginURLPathFunc                 func(*Plugin) string
	decryptFunc                          func(*Plugin, []byte, []byte) ([]byte, error)
	encodeFunc                          func(*Plugin, []byte) string
	encryptFunc                          func(*Plugin, []byte, []byte) ([]byte, error)
	generateAndStoreOAuthTokenFunc       func(*Plugin, string, url.Values, bool) error
	generateAndStorePatTokenFunc         func(*Plugin, string, string) error
	decodeFunc                           func(*Plugin, string) ([]byte, error)
	parseAuthTokenFunc                   func(*Plugin, string) (string, error)
	postTaskPreviewFunc                  func(*Plugin, []string, string, string) (*model.Post, string)
	postPullRequestPreviewFunc           func(*Plugin, []string, string, string, string) (*model.Post, string)
	postBuildDetailsPreviewFunc          func(*Plugin, []string, string, string, string) (*model.Post, string)
	postReleaseDetailsPreviewFunc        func(*Plugin, []string, string, string, string) (*model.Post, string)
}

// getConfiguration retrieves the active configuration under lock, making it safe to use
// concurrently. The active configuration may change underneath the client of this method, but
// the struct returned by this API call is considered immutable.
func (p *Plugin) getConfiguration() *config.Configuration {
	p.configurationLock.RLock()
	defer p.configurationLock.RUnlock()

	if p.configuration == nil {
		return &config.Configuration{}
	}

	return p.configuration
}

// setConfiguration replaces the active configuration under lock.
//
// Do not call setConfiguration while holding the configurationLock, as sync.Mutex is not
// reentrant. In particular, avoid using the plugin API entirely, as this may in turn trigger a
// hook back into the plugin. If that hook attempts to acquire this lock, a deadlock may occur.
//
// This method panics if setConfiguration is called with the existing configuration. This almost
// certainly means that the configuration was modified without being cloned and may result in
// an unsafe access.
func (p *Plugin) setConfiguration(configuration *config.Configuration) {
	p.configurationLock.Lock()
	defer p.configurationLock.Unlock()

	if configuration != nil && p.configuration == configuration {
		// Ignore assignment if the configuration struct is empty. Go will optimize the
		// allocation for same to point at the same memory address, breaking the check
		// above.
		if reflect.ValueOf(*configuration).NumField() == 0 {
			return
		}

		panic("setConfiguration called with the existing configuration")
	}

	p.configuration = configuration
}

// Initializes a bot user
func (p *Plugin) initBotUser() error {
	botID, err := p.Helpers.EnsureBot(&model.Bot{
		Username:    constants.BotUsername,
		DisplayName: constants.BotDisplayName,
		Description: constants.BotDescription,
	}, plugin.ProfileImagePath(filepath.Join("public/assets", "azurebot.png")))
	if err != nil {
		return errors.Wrap(err, "cannot create bot")
	}

	p.botUserID = botID
	return nil
}

// ServeHTTP demonstrates a plugin that handles HTTP requests.
func (p *Plugin) ServeHTTP(_ *plugin.Context, w http.ResponseWriter, r *http.Request) {
	p.router.ServeHTTP(w, r)
}

// Function to check if link is present in the message and return link data
func IsLinkPresent(msg string, regex string) ([]string, string, bool) {
	if isLinkPresentFunc != nil {
		return isLinkPresentFunc(msg, regex)
	}
	linkRegex := regexp.MustCompile(regex)
	link := linkRegex.FindString(msg)
	if link == "" {
		return nil, "", false
	}

	data := strings.Split(link, "/")
	return data, link, true
}

func (p *Plugin) MessageWillBePosted(_ *plugin.Context, post *model.Post) (*model.Post, string) {
	// Check if a message contains a work item link.
	if taskData, _, isValid := IsLinkPresent(post.Message, constants.TaskLinkRegex); isValid {
		newPost, msg := p.PostTaskPreview(taskData, post.UserId, post.ChannelId)
		return newPost, msg
	}

	// Check if a message contains a pull request link.
	if pullRequestData, link, isValid := IsLinkPresent(post.Message, constants.PullRequestLinkRegex); isValid {
		newPost, msg := p.PostPullRequestPreview(pullRequestData, link, post.UserId, post.ChannelId)
		return newPost, msg
	}

	// Check if a message contains a pipeline build link.
	if buildDetailsData, link, isValid := IsLinkPresent(post.Message, constants.BuildDetailsLinkRegex); isValid {
		newPost, msg := p.PostBuildDetailsPreview(buildDetailsData, link, post.UserId, post.ChannelId)
		return newPost, msg
	}

	// Check if a message contains a pipeline release link.
	if releaseDetailsData, link, isValid := IsLinkPresent(post.Message, constants.ReleaseDetailsLinkRegex); isValid {
		newPost, msg := p.PostReleaseDetailsPreview(releaseDetailsData, link, post.UserId, post.ChannelId)
		return newPost, msg
	}

	return nil, ""
}
