package app

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/magalab/dbl/internal/assistant"
	"github.com/magalab/dbl/internal/connection"
	"github.com/magalab/dbl/internal/preferences"
)

type etcdState struct {
	etcdStore                connection.Configuration
	etcdAdmin                connection.EtcdAdmin
	etcdSection              string
	etcdToolbarSection       string
	etcdSidebarSection       string
	etcdPendingSection       string
	etcdGlobalSearch         bool
	etcdKeysLoaded           bool
	etcdPaneWidth            float32
	etcdDashboard            connection.EtcdDashboard
	etcdPreviousMetrics      connection.EtcdMetrics
	etcdGRPCRequestRate      float64
	etcdGRPCFailureRate      float64
	etcdMetricsRateAvailable bool
	etcdDashboardLoading     bool
	etcdDashboardLoaded      bool
	etcdDashboardError       string
	etcdAuthOverview         connection.EtcdAuthOverview
	etcdAuthLoading          bool
	etcdAuthLoaded           bool
	etcdAuthError            string
	etcdLeases               []int64
	etcdLeasesLoaded         bool
	etcdLeasesLoading        bool
	etcdLeaseListError       string
	etcdSelectedLeaseID      int64
	etcdSelectedLeaseInfo    connection.EtcdLeaseInfo
	etcdLeaseDetailsLoading  bool
	etcdLeaseDetailsError    string
	etcdGrantLeaseOpen       bool
	etcdGrantLeaseTTL        string
	etcdAuthTab              string
	etcdSelectedUser         string
	etcdUserDetails          connection.EtcdUser
	etcdSelectedRole         string
	etcdRoleDetails          connection.EtcdRole
	etcdCreateKeyOpen        bool
	etcdNewKey               string
	etcdNewValue             string
	etcdNewValueEditor       *editor.State
	etcdNewValueFormat       string
	etcdNewLeasePolicy       string
	etcdNewLeaseTTL          string
	etcdNewLease             string
	etcdCreateUserOpen       bool
	etcdNewUsername          string
	etcdNewPassword          string
	etcdChangePassword       string
	etcdGrantRoleName        string
	etcdCreateRoleOpen       bool
	etcdNewRole              string
	etcdPermissionKey        string
	etcdPermissionType       string
	etcdPermissionScope      string
	etcdGrantRoleOpen        bool
	etcdGrantPermissionOpen  bool
	etcdCancel               context.CancelFunc
	etcdPrefix               string
	etcdUsePrefix            bool
	etcdStartKey             string
	etcdEntries              []connection.EtcdEntry
	etcdSelectedKey          string
	etcdSelected             connection.EtcdEntry
	etcdLeaseInfo            connection.EtcdLeaseInfo
	etcdLeaseInfoErr         string
	etcdLeaseInfoLoading     bool
	etcdValue                string
	etcdLease                string
	etcdDeleteCount          int64
	etcdDeleteReady          bool
	etcdDeletePrefix         bool
	etcdDeleteTargetKey      string
	etcdDeleteTargetPrefix   bool
	etcdWriteReady           bool
	etcdWriteConfirmation    etcdWriteConfirmation
	etcdWatchRevision        string
	etcdWatchEvents          []connection.EtcdWatchEvent
	etcdWatching             bool
}

type mongoState struct {
	mongoCancel            context.CancelFunc
	mongoDatabases         []string
	mongoCollections       []string
	mongoIndexes           []connection.DocumentIndex
	mongoIndexError        string
	mongoIndexesLoading    bool
	mongoSelectedDB        string
	mongoSelectedColl      string
	mongoDocuments         []connection.Document
	mongoNextOffset        uint64
	mongoHasMore           bool
	mongoFilter            string
	mongoProjection        string
	mongoPipeline          string
	mongoFilterEditor      *editor.State
	mongoProjectionEditor  *editor.State
	mongoPipelineEditor    *editor.State
	mongoUsePipeline       bool
	mongoSelectedID        string
	mongoOriginalJSON      string
	mongoEditor            *editor.State
	mongoNewDocument       bool
	mongoDocumentTruncated bool
	mongoShowDiff          bool
	mongoTreeVisible       bool
	mongoTreeExpanded      map[string]bool
}

type redisState struct {
	redisMatch                   string
	redisGroupByPrefix           bool
	redisGroupDelimiter          string
	redisGroupExpanded           map[string]bool
	redisKeyTTLDeadlines         map[string]time.Time
	redisTTLNow                  time.Time
	redisTTLRefreshTimer         *time.Timer
	redisTTLRefreshGeneration    uint64
	redisOverview                bool
	redisKeyListWidth            float32
	redisCursor                  uint64
	redisDeleteConfirmKey        string
	redisDeleteConfirmGeneration uint64
	redisDeleteConfirmTimer      *time.Timer
	redisHasMore                 bool
	redisKeys                    []string
	redisKeySelection            stringSelection
	redisKeyMetadata             map[string]connection.KeyInfo
	redisSelectedKey             string
	redisInfo                    connection.KeyInfo
	redisPage                    connection.KeyValuePage
	redisValueCursor             string
	redisValueDraft              string
	redisEntryField              string
	redisEntryScore              string
	redisEntryFilter             string
	redisEntryEditorOpen         bool
	showRedisKeyEditor           bool
	redisNewKey                  string
	redisNewType                 string
	redisNewTypeChoice           string
	redisNewTTLMode              string
	redisNewTTLSeconds           string
	redisNewValue                string
	redisNewStreamID             string
	redisNewEntries              []redisEntryDraft
	redisJSONSupportKnown        bool
	redisJSONSupported           bool
	redisJSONChecking            bool
	redisJSONSupportError        string
	redisJSONSupportConnectionID string
	showRedisAliasEditor         bool
	redisAliasDB                 int
	redisAliasDraft              string
}

type aiState struct {
	aiModelCache          map[string][]string
	aiModelsError         string
	aiModelsLoading       bool
	aiProviders           []preferences.AIProvider
	aiProviderID          string
	aiDefaultProviderID   string
	aiProviderName        string
	aiProviderNew         bool
	aiProviderNameEditing bool
	aiOptionsExpanded     bool
	aiSettings            preferences.AISettings
	aiEnabled             bool
	aiEndpoint            string
	aiModel               string
	aiAPIKey              string
	aiRemoveKey           bool
	aiPrompt              string
	aiPromptTemplate      string
	aiMode                string
	aiResponseMode        string
	aiIncludeSQL          bool
	aiIncludeError        bool
	aiIncludeSchema       bool
	aiIncludeMongoQuery   bool
	aiIncludeRedisMeta    bool
	aiIncludeEtcdMeta     bool
	aiRequestError        string
	aiResponse            string
	aiPreview             string
	aiPreparedMessages    []assistant.Message
	aiPreparedSettings    preferences.AISettings
	aiPrepared            bool
	aiCancel              context.CancelFunc
	aiRunning             bool
	showAI                bool
	aiFullPage            bool
	aiDraftPending        bool
	aiDraftApproved       bool
	aiDraftStatement      string
}

type profileEditorState struct {
	selectedProfileID      string
	profileDriver          string
	profileTestFingerprint string
	profileTestState       uint8
	profileTestMessage     string
	profileTestDetails     string
	profileName            string
	profileGroup           string
	profileEnvironment     string
	profileHost            string
	profilePort            string
	profileTLSMode         string
	profileDatabase        string
	profileRedisDB         string
	profileRedisAliases    map[int]string
	profileAuthSource      string
	profileTLSCAPath       string
	profileTLSCertPath     string
	profileTLSKeyPath      string
	profileSecretVisible   bool
	profileSecretLoading   bool
	profileSecretRequestID uint64
	profileSecretFromVault bool
	profileUsername        string
	profileSecret          string
	profileCredential      string
	removeCredential       bool
	profileReadOnly        bool
	profileFavorite        bool
	showConnectionEditor   bool
	connectionEditorOffset ui.Point
}
