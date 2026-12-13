// Package security provides the security-management and Nexus-compatible API.
package security

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

// Client executes security operations using the shared kkRepo transport.
type Client struct {
	client *client.Client
}

// NewClient creates a security sub-client.
func NewClient(c *client.Client) *Client {
	return &Client{client: c}
}

func request[T any](c *Client, ctx context.Context, method, path string, body any, statuses ...int) (T, error) {
	var result T
	err := c.client.Do(ctx, method, path, body, &result, statuses...)
	return result, err
}

func requestWithoutResult(c *Client, ctx context.Context, method, path string, body any, status int) error {
	return c.client.Do(ctx, method, path, body, nil, status)
}

func queryPath(path string, values url.Values) string {
	if encoded := values.Encode(); encoded != "" {
		return path + "?" + encoded
	}
	return path
}

func addQuery[T any](values url.Values, name string, value *T) {
	if value != nil {
		values.Set(name, fmt.Sprint(*value))
	}
}

// GetSecurityUiContext reads bootstrap, session, and permissions context.
func (c *Client) GetSecurityUiContext(ctx context.Context) (*UiContext, error) {
	result, err := request[UiContext](c, ctx, http.MethodGet, "internal/security/context", nil, http.StatusOK)
	return &result, err
}

// GetAdminBootstrapStatus reads initial administrator setup status.
func (c *Client) GetAdminBootstrapStatus(ctx context.Context) (*AdminBootstrapStatus, error) {
	result, err := request[AdminBootstrapStatus](c, ctx, http.MethodGet, "internal/security/bootstrap", nil, http.StatusOK)
	return &result, err
}

// InitializeAdmin initializes the built-in administrator.
func (c *Client) InitializeAdmin(ctx context.Context, requestBody AdminBootstrapCommand) (*UserView, error) {
	result, err := request[UserView](c, ctx, http.MethodPost, "internal/security/bootstrap/admin", requestBody, http.StatusOK)
	return &result, err
}

// GetSecuritySummary reads security catalog counts.
func (c *Client) GetSecuritySummary(ctx context.Context) (*SecuritySummary, error) {
	result, err := request[SecuritySummary](c, ctx, http.MethodGet, "internal/security/summary", nil, http.StatusOK)
	return &result, err
}

// GetSecuritySession reads the authenticated session.
func (c *Client) GetSecuritySession(ctx context.Context) (*SessionView, error) {
	result, err := request[SessionView](c, ctx, http.MethodGet, "internal/security/session", nil, http.StatusOK)
	return &result, err
}

// GetEffectivePermissions lists permissions for the current principal.
func (c *Client) GetEffectivePermissions(ctx context.Context) ([]string, error) {
	return request[[]string](c, ctx, http.MethodGet, "internal/security/permissions", nil, http.StatusOK)
}

// GetContentSelectorManagementOptions reads selector management options.
func (c *Client) GetContentSelectorManagementOptions(ctx context.Context) (*ContentSelectorOptions, error) {
	result, err := request[ContentSelectorOptions](c, ctx, http.MethodGet, "internal/security/content-selectors/options", nil, http.StatusOK)
	return &result, err
}

// PreviewContentSelector previews a content-selector expression.
func (c *Client) PreviewContentSelector(ctx context.Context, requestBody ContentSelectorPreviewCommand) (*ContentSelectorPreviewResult, error) {
	result, err := request[ContentSelectorPreviewResult](c, ctx, http.MethodPost, "service/rest/internal/ui/content-selectors/preview", requestBody, http.StatusOK)
	return &result, err
}

// GetLoginOptions reads enabled login methods.
func (c *Client) GetLoginOptions(ctx context.Context) (*LoginOptions, error) {
	result, err := request[LoginOptions](c, ctx, http.MethodGet, "internal/security/login/options", nil, http.StatusOK)
	return &result, err
}

// LoginWithPassword signs in with a username and password.
func (c *Client) LoginWithPassword(ctx context.Context, requestBody LoginCommand) (*LoginResult, error) {
	result, err := request[LoginResult](c, ctx, http.MethodPost, "internal/security/login", requestBody, http.StatusOK)
	return &result, err
}

// EstablishBasicAuthSession establishes a browser session from Basic authentication.
func (c *Client) EstablishBasicAuthSession(ctx context.Context, params EstablishBasicAuthSessionParams) error {
	query := url.Values{}
	addQuery(query, "returnTo", params.ReturnTo)
	return requestWithoutResult(c, ctx, http.MethodGet, queryPath("internal/security/basic/login", query), nil, http.StatusFound)
}

// EstablishBasicAuthSessionParams contains optional redirect parameters.
type EstablishBasicAuthSessionParams struct {
	ReturnTo *string
}

// StartOidcLogin starts OIDC authorization-code login.
func (c *Client) StartOidcLogin(ctx context.Context, params StartOidcLoginParams) error {
	query := url.Values{}
	addQuery(query, "returnTo", params.ReturnTo)
	return requestWithoutResult(c, ctx, http.MethodGet, queryPath("internal/security/oidc/login", query), nil, http.StatusFound)
}

// StartOidcLoginParams contains optional redirect parameters.
type StartOidcLoginParams struct {
	ReturnTo *string
}

// CompleteOidcLogin completes an OIDC login callback.
func (c *Client) CompleteOidcLogin(ctx context.Context, params CompleteOidcLoginParams) error {
	query := url.Values{}
	addQuery(query, "state", params.State)
	addQuery(query, "code", params.Code)
	addQuery(query, "id_token", params.IDToken)
	addQuery(query, "access_token", params.AccessToken)
	addQuery(query, "error", params.Error)
	addQuery(query, "error_description", params.ErrorDescription)
	return requestWithoutResult(c, ctx, http.MethodGet, queryPath("internal/security/oidc/callback", query), nil, http.StatusFound)
}

// CompleteOidcLoginParams contains optional OIDC callback query parameters.
type CompleteOidcLoginParams struct {
	State            *string
	Code             *string
	IDToken          *string
	AccessToken      *string
	Error            *string
	ErrorDescription *string
}

// Logout clears the current browser session.
func (c *Client) Logout(ctx context.Context, params LogoutParams) error {
	query := url.Values{}
	addQuery(query, "returnTo", params.ReturnTo)
	return requestWithoutResult(c, ctx, http.MethodGet, queryPath("internal/security/logout", query), nil, http.StatusFound)
}

// LogoutParams contains optional redirect parameters.
type LogoutParams struct {
	ReturnTo *string
}

// ListSecurityUsersParams contains optional user filters.
type ListSecurityUsersParams struct {
	Source *string
	UserID *string
}

// ListSecurityUsers lists security users matching the supplied filters.
func (c *Client) ListSecurityUsers(ctx context.Context, params ListSecurityUsersParams) ([]UserView, error) {
	query := url.Values{}
	addQuery(query, "source", params.Source)
	addQuery(query, "userId", params.UserID)
	return request[[]UserView](c, ctx, http.MethodGet, queryPath("internal/security/users", query), nil, http.StatusOK)
}

// CreateSecurityUser creates a security user.
func (c *Client) CreateSecurityUser(ctx context.Context, requestBody UserCommand) (*UserView, error) {
	result, err := request[UserView](c, ctx, http.MethodPost, "internal/security/users", requestBody, http.StatusOK)
	return &result, err
}

// UpdateSecurityUser updates a security user.
func (c *Client) UpdateSecurityUser(ctx context.Context, source, userID string, requestBody UserCommand) (*UserView, error) {
	path := "internal/security/users/" + url.PathEscape(source) + "/" + url.PathEscape(userID)
	result, err := request[UserView](c, ctx, http.MethodPut, path, requestBody, http.StatusOK)
	return &result, err
}

// DeleteSecurityUser deletes a security user.
func (c *Client) DeleteSecurityUser(ctx context.Context, source, userID string) error {
	path := "internal/security/users/" + url.PathEscape(source) + "/" + url.PathEscape(userID)
	return requestWithoutResult(c, ctx, http.MethodDelete, path, nil, http.StatusOK)
}

// ListSecurityRoles lists security roles.
func (c *Client) ListSecurityRoles(ctx context.Context) ([]RoleView, error) {
	return request[[]RoleView](c, ctx, http.MethodGet, "internal/security/roles", nil, http.StatusOK)
}

// CreateSecurityRole creates a security role.
func (c *Client) CreateSecurityRole(ctx context.Context, requestBody RoleCommand) (*RoleView, error) {
	result, err := request[RoleView](c, ctx, http.MethodPost, "internal/security/roles", requestBody, http.StatusOK)
	return &result, err
}

// UpdateSecurityRole updates a security role.
func (c *Client) UpdateSecurityRole(ctx context.Context, roleID string, requestBody RoleCommand) (*RoleView, error) {
	result, err := request[RoleView](c, ctx, http.MethodPut, "internal/security/roles/"+url.PathEscape(roleID), requestBody, http.StatusOK)
	return &result, err
}

// DeleteSecurityRole deletes a security role.
func (c *Client) DeleteSecurityRole(ctx context.Context, roleID string) error {
	return requestWithoutResult(c, ctx, http.MethodDelete, "internal/security/roles/"+url.PathEscape(roleID), nil, http.StatusOK)
}

// UpdateSecurityRoleExternalMappings replaces a role's external identity mappings.
func (c *Client) UpdateSecurityRoleExternalMappings(ctx context.Context, roleID string, mappings []ExternalRoleMapping) (*RoleView, error) {
	result, err := request[RoleView](c, ctx, http.MethodPut, "internal/security/roles/"+url.PathEscape(roleID)+"/external-mappings", mappings, http.StatusOK)
	return &result, err
}

// ListSecurityPrivileges lists privileges.
func (c *Client) ListSecurityPrivileges(ctx context.Context) ([]PrivilegeView, error) {
	return request[[]PrivilegeView](c, ctx, http.MethodGet, "internal/security/privileges", nil, http.StatusOK)
}

// CreateSecurityPrivilege creates a privilege.
func (c *Client) CreateSecurityPrivilege(ctx context.Context, requestBody PrivilegeCommand) (*PrivilegeView, error) {
	result, err := request[PrivilegeView](c, ctx, http.MethodPost, "internal/security/privileges", requestBody, http.StatusOK)
	return &result, err
}

// UpdateSecurityPrivilege updates a privilege.
func (c *Client) UpdateSecurityPrivilege(ctx context.Context, privilegeID string, requestBody PrivilegeCommand) (*PrivilegeView, error) {
	result, err := request[PrivilegeView](c, ctx, http.MethodPut, "internal/security/privileges/"+url.PathEscape(privilegeID), requestBody, http.StatusOK)
	return &result, err
}

// DeleteSecurityPrivilege deletes a privilege.
func (c *Client) DeleteSecurityPrivilege(ctx context.Context, privilegeID string) error {
	return requestWithoutResult(c, ctx, http.MethodDelete, "internal/security/privileges/"+url.PathEscape(privilegeID), nil, http.StatusOK)
}

// ListSecurityRealms lists configured authentication realms.
func (c *Client) ListSecurityRealms(ctx context.Context) ([]RealmView, error) {
	return request[[]RealmView](c, ctx, http.MethodGet, "internal/security/realms", nil, http.StatusOK)
}

// ReplaceSecurityRealms replaces the authentication realm configuration.
func (c *Client) ReplaceSecurityRealms(ctx context.Context, requestBody []RealmCommand) ([]RealmView, error) {
	return request[[]RealmView](c, ctx, http.MethodPut, "internal/security/realms", requestBody, http.StatusOK)
}

// GetLdapSettings reads LDAP realm settings.
func (c *Client) GetLdapSettings(ctx context.Context) (*LdapSettings, error) {
	result, err := request[LdapSettings](c, ctx, http.MethodGet, "internal/security/ldap", nil, http.StatusOK)
	return &result, err
}

// UpdateLdapSettings updates LDAP realm settings; a nil body omits the optional request body.
func (c *Client) UpdateLdapSettings(ctx context.Context, requestBody *LdapSettings) (*LdapSettings, error) {
	result, err := request[LdapSettings](c, ctx, http.MethodPut, "internal/security/ldap", requestBody, http.StatusOK)
	return &result, err
}

// GetOidcSettings reads OIDC realm settings.
func (c *Client) GetOidcSettings(ctx context.Context) (*OidcSettings, error) {
	result, err := request[OidcSettings](c, ctx, http.MethodGet, "internal/security/oidc", nil, http.StatusOK)
	return &result, err
}

// UpdateOidcSettings updates OIDC realm settings.
func (c *Client) UpdateOidcSettings(ctx context.Context, requestBody OidcSettings) (*OidcSettings, error) {
	result, err := request[OidcSettings](c, ctx, http.MethodPut, "internal/security/oidc", requestBody, http.StatusOK)
	return &result, err
}

// GetAnonymousSettings reads anonymous access settings.
func (c *Client) GetAnonymousSettings(ctx context.Context) (*AnonymousSettings, error) {
	result, err := request[AnonymousSettings](c, ctx, http.MethodGet, "internal/security/anonymous", nil, http.StatusOK)
	return &result, err
}

// UpdateAnonymousSettings updates anonymous access settings.
func (c *Client) UpdateAnonymousSettings(ctx context.Context, requestBody AnonymousSettingsCommand) (*AnonymousSettings, error) {
	result, err := request[AnonymousSettings](c, ctx, http.MethodPut, "internal/security/anonymous", requestBody, http.StatusOK)
	return &result, err
}

// UpdateAnonymousAccount sets the account used for anonymous access.
func (c *Client) UpdateAnonymousAccount(ctx context.Context, requestBody AnonymousAccountCommand) (*AnonymousSettings, error) {
	result, err := request[AnonymousSettings](c, ctx, http.MethodPut, "internal/security/anonymous/account", requestBody, http.StatusOK)
	return &result, err
}

// ListSecurityApiKeys lists API-key metadata.
func (c *Client) ListSecurityApiKeys(ctx context.Context) ([]ApiKeyView, error) {
	return request[[]ApiKeyView](c, ctx, http.MethodGet, "internal/security/api-keys", nil, http.StatusOK)
}

// CreateSecurityApiKey creates or retrieves an owner-issued user token.
func (c *Client) CreateSecurityApiKey(ctx context.Context, requestBody ApiKeyCommand) (*CreatedApiKey, error) {
	result, err := request[CreatedApiKey](c, ctx, http.MethodPost, "internal/security/api-keys", requestBody, http.StatusOK)
	return &result, err
}

// ListCurrentUserApiKeys lists API-key metadata owned by the current user.
func (c *Client) ListCurrentUserApiKeys(ctx context.Context) ([]ApiKeyView, error) {
	return request[[]ApiKeyView](c, ctx, http.MethodGet, "internal/security/api-keys/current", nil, http.StatusOK)
}

// CreateCurrentUserApiKey creates an API key for the current user.
func (c *Client) CreateCurrentUserApiKey(ctx context.Context, requestBody *ApiKeyCommand) (*CreatedApiKey, error) {
	result, err := request[CreatedApiKey](c, ctx, http.MethodPost, "internal/security/api-keys/current", requestBody, http.StatusOK)
	return &result, err
}

// ResetCurrentUserApiKey rotates an API key owned by the current user.
func (c *Client) ResetCurrentUserApiKey(ctx context.Context, id int64) (*CreatedApiKey, error) {
	path := fmt.Sprintf("internal/security/api-keys/current/%d/reset", id)
	result, err := request[CreatedApiKey](c, ctx, http.MethodPost, path, nil, http.StatusOK)
	return &result, err
}

// DeleteSecurityApiKey deletes an API key.
func (c *Client) DeleteSecurityApiKey(ctx context.Context, id int64) error {
	return requestWithoutResult(c, ctx, http.MethodDelete, fmt.Sprintf("internal/security/api-keys/%d", id), nil, http.StatusOK)
}

// DeleteCurrentUserApiKey deletes an API key owned by the current user.
func (c *Client) DeleteCurrentUserApiKey(ctx context.Context, id int64) error {
	return requestWithoutResult(c, ctx, http.MethodDelete, fmt.Sprintf("internal/security/api-keys/current/%d", id), nil, http.StatusOK)
}

// SearchSecurityAuditLogParams contains audit-log filters and pagination.
type SearchSecurityAuditLogParams struct {
	Q           *string
	ActorSource *string
	ActorUserID *string
	RemoteAddr  *string
	Method      *string
	Path        *string
	Permission  *string
	Status      *int
	Outcome     *string
	From        *string
	To          *string
	Page        *int
	Size        *int
}

// SearchSecurityAuditLog searches security audit events.
func (c *Client) SearchSecurityAuditLog(ctx context.Context, params SearchSecurityAuditLogParams) (*AuditLogPage, error) {
	query := url.Values{}
	addQuery(query, "q", params.Q)
	addQuery(query, "actorSource", params.ActorSource)
	addQuery(query, "actorUserId", params.ActorUserID)
	addQuery(query, "remoteAddr", params.RemoteAddr)
	addQuery(query, "method", params.Method)
	addQuery(query, "path", params.Path)
	addQuery(query, "permission", params.Permission)
	addQuery(query, "status", params.Status)
	addQuery(query, "outcome", params.Outcome)
	addQuery(query, "from", params.From)
	addQuery(query, "to", params.To)
	addQuery(query, "page", params.Page)
	addQuery(query, "size", params.Size)
	result, err := request[AuditLogPage](c, ctx, http.MethodGet, queryPath("internal/security/audit-log", query), nil, http.StatusOK)
	return &result, err
}

// NexusListSecurityUsersParams contains optional user filters.
type NexusListSecurityUsersParams struct {
	UserID *string
	Source *string
}

// NexusListSecurityUsers lists users using the Nexus-compatible route.
func (c *Client) NexusListSecurityUsers(ctx context.Context, params NexusListSecurityUsersParams) ([]NexusUser, error) {
	query := url.Values{}
	addQuery(query, "userId", params.UserID)
	addQuery(query, "source", params.Source)
	return request[[]NexusUser](c, ctx, http.MethodGet, queryPath("service/rest/v1/security/users", query), nil, http.StatusOK)
}

// NexusCreateSecurityUser creates a local user.
func (c *Client) NexusCreateSecurityUser(ctx context.Context, requestBody NexusCreateUser) (*NexusUser, error) {
	result, err := request[NexusUser](c, ctx, http.MethodPost, "service/rest/v1/security/users", requestBody, http.StatusOK)
	return &result, err
}

// NexusListUserSources lists configured user sources.
func (c *Client) NexusListUserSources(ctx context.Context) ([]NexusUserSource, error) {
	return request[[]NexusUserSource](c, ctx, http.MethodGet, "service/rest/v1/security/user-sources", nil, http.StatusOK)
}

// NexusUpdateSecurityUser updates a user and expects HTTP 204.
func (c *Client) NexusUpdateSecurityUser(ctx context.Context, userID string, requestBody NexusUser) error {
	return requestWithoutResult(c, ctx, http.MethodPut, "service/rest/v1/security/users/"+url.PathEscape(userID), requestBody, http.StatusNoContent)
}

// NexusDeleteSecurityUserParams contains the optional user source.
type NexusDeleteSecurityUserParams struct {
	Source *string
}

// NexusDeleteSecurityUser deletes a local user.
func (c *Client) NexusDeleteSecurityUser(ctx context.Context, userID string, params NexusDeleteSecurityUserParams) error {
	query := url.Values{}
	addQuery(query, "source", params.Source)
	path := "service/rest/v1/security/users/" + url.PathEscape(userID)
	return requestWithoutResult(c, ctx, http.MethodDelete, queryPath(path, query), nil, http.StatusNoContent)
}

// NexusChangeUserPassword changes a local user's password.
func (c *Client) NexusChangeUserPassword(ctx context.Context, userID, password string) error {
	path := "service/rest/v1/security/users/" + url.PathEscape(userID) + "/change-password"
	return requestWithoutResult(c, ctx, http.MethodPut, path, password, http.StatusNoContent)
}

// NexusListSecurityRolesParams contains the optional role source.
type NexusListSecurityRolesParams struct {
	Source *string
}

// NexusListSecurityRoles lists roles ordered by role ID.
func (c *Client) NexusListSecurityRoles(ctx context.Context, params NexusListSecurityRolesParams) ([]NexusRole, error) {
	query := url.Values{}
	addQuery(query, "source", params.Source)
	return request[[]NexusRole](c, ctx, http.MethodGet, queryPath("service/rest/v1/security/roles", query), nil, http.StatusOK)
}

// NexusCreateSecurityRole creates a role.
func (c *Client) NexusCreateSecurityRole(ctx context.Context, requestBody NexusRole) (*NexusRole, error) {
	result, err := request[NexusRole](c, ctx, http.MethodPost, "service/rest/v1/security/roles", requestBody, http.StatusOK)
	return &result, err
}

// NexusGetSecurityRoleParams contains the optional role source.
type NexusGetSecurityRoleParams struct {
	Source *string
}

// NexusGetSecurityRole reads a role.
func (c *Client) NexusGetSecurityRole(ctx context.Context, id string, params NexusGetSecurityRoleParams) (*NexusRole, error) {
	query := url.Values{}
	addQuery(query, "source", params.Source)
	path := queryPath("service/rest/v1/security/roles/"+url.PathEscape(id), query)
	result, err := request[NexusRole](c, ctx, http.MethodGet, path, nil, http.StatusOK)
	return &result, err
}

// NexusUpdateSecurityRole updates a role.
func (c *Client) NexusUpdateSecurityRole(ctx context.Context, id string, requestBody NexusRole) error {
	return requestWithoutResult(c, ctx, http.MethodPut, "service/rest/v1/security/roles/"+url.PathEscape(id), requestBody, http.StatusNoContent)
}

// NexusDeleteSecurityRole deletes a role.
func (c *Client) NexusDeleteSecurityRole(ctx context.Context, id string) error {
	return requestWithoutResult(c, ctx, http.MethodDelete, "service/rest/v1/security/roles/"+url.PathEscape(id), nil, http.StatusNoContent)
}

// NexusListSecurityPrivileges lists Nexus-compatible privileges.
func (c *Client) NexusListSecurityPrivileges(ctx context.Context) ([]NexusPrivilege, error) {
	return request[[]NexusPrivilege](c, ctx, http.MethodGet, "service/rest/v1/security/privileges", nil, http.StatusOK)
}

// NexusGetSecurityPrivilege reads a privilege.
func (c *Client) NexusGetSecurityPrivilege(ctx context.Context, privilegeID string) (*NexusPrivilege, error) {
	result, err := request[NexusPrivilege](c, ctx, http.MethodGet, "service/rest/v1/security/privileges/"+url.PathEscape(privilegeID), nil, http.StatusOK)
	return &result, err
}

// NexusDeleteSecurityPrivilege deletes a privilege.
func (c *Client) NexusDeleteSecurityPrivilege(ctx context.Context, privilegeID string) error {
	return requestWithoutResult(c, ctx, http.MethodDelete, "service/rest/v1/security/privileges/"+url.PathEscape(privilegeID), nil, http.StatusNoContent)
}

// NexusCreateApplicationPrivilege creates an application privilege.
func (c *Client) NexusCreateApplicationPrivilege(ctx context.Context, requestBody NexusPrivilege) error {
	return requestWithoutResult(c, ctx, http.MethodPost, "service/rest/v1/security/privileges/application", requestBody, http.StatusCreated)
}

// NexusUpdateApplicationPrivilege updates an application privilege.
func (c *Client) NexusUpdateApplicationPrivilege(ctx context.Context, privilegeID string, requestBody NexusPrivilege) error {
	path := "service/rest/v1/security/privileges/application/" + url.PathEscape(privilegeID)
	return requestWithoutResult(c, ctx, http.MethodPut, path, requestBody, http.StatusNoContent)
}

// NexusCreateWildcardPrivilege creates a wildcard privilege.
func (c *Client) NexusCreateWildcardPrivilege(ctx context.Context, requestBody NexusPrivilege) error {
	return requestWithoutResult(c, ctx, http.MethodPost, "service/rest/v1/security/privileges/wildcard", requestBody, http.StatusCreated)
}

// NexusUpdateWildcardPrivilege updates a wildcard privilege.
func (c *Client) NexusUpdateWildcardPrivilege(ctx context.Context, privilegeID string, requestBody NexusPrivilege) error {
	path := "service/rest/v1/security/privileges/wildcard/" + url.PathEscape(privilegeID)
	return requestWithoutResult(c, ctx, http.MethodPut, path, requestBody, http.StatusNoContent)
}

// NexusCreateRepositoryAdminPrivilege creates a repository-admin privilege.
func (c *Client) NexusCreateRepositoryAdminPrivilege(ctx context.Context, requestBody NexusPrivilege) error {
	return requestWithoutResult(c, ctx, http.MethodPost, "service/rest/v1/security/privileges/repository-admin", requestBody, http.StatusCreated)
}

// NexusUpdateRepositoryAdminPrivilege updates a repository-admin privilege.
func (c *Client) NexusUpdateRepositoryAdminPrivilege(ctx context.Context, privilegeID string, requestBody NexusPrivilege) error {
	path := "service/rest/v1/security/privileges/repository-admin/" + url.PathEscape(privilegeID)
	return requestWithoutResult(c, ctx, http.MethodPut, path, requestBody, http.StatusNoContent)
}

// NexusCreateRepositoryViewPrivilege creates a repository-view privilege.
func (c *Client) NexusCreateRepositoryViewPrivilege(ctx context.Context, requestBody NexusPrivilege) error {
	return requestWithoutResult(c, ctx, http.MethodPost, "service/rest/v1/security/privileges/repository-view", requestBody, http.StatusCreated)
}

// NexusUpdateRepositoryViewPrivilege updates a repository-view privilege.
func (c *Client) NexusUpdateRepositoryViewPrivilege(ctx context.Context, privilegeID string, requestBody NexusPrivilege) error {
	path := "service/rest/v1/security/privileges/repository-view/" + url.PathEscape(privilegeID)
	return requestWithoutResult(c, ctx, http.MethodPut, path, requestBody, http.StatusNoContent)
}

// NexusCreateContentSelectorPrivilege creates a content-selector privilege.
func (c *Client) NexusCreateContentSelectorPrivilege(ctx context.Context, requestBody NexusPrivilege) error {
	return requestWithoutResult(c, ctx, http.MethodPost, "service/rest/v1/security/privileges/repository-content-selector", requestBody, http.StatusCreated)
}

// NexusUpdateContentSelectorPrivilege updates a content-selector privilege.
func (c *Client) NexusUpdateContentSelectorPrivilege(ctx context.Context, privilegeID string, requestBody NexusPrivilege) error {
	path := "service/rest/v1/security/privileges/repository-content-selector/" + url.PathEscape(privilegeID)
	return requestWithoutResult(c, ctx, http.MethodPut, path, requestBody, http.StatusNoContent)
}

// NexusListAvailableRealms lists authentication realms available in the server.
func (c *Client) NexusListAvailableRealms(ctx context.Context) ([]NexusRealm, error) {
	return request[[]NexusRealm](c, ctx, http.MethodGet, "service/rest/v1/security/realms/available", nil, http.StatusOK)
}

// NexusListActiveRealms lists active realm IDs in configured order.
func (c *Client) NexusListActiveRealms(ctx context.Context) ([]string, error) {
	return request[[]string](c, ctx, http.MethodGet, "service/rest/v1/security/realms/active", nil, http.StatusOK)
}

// NexusReplaceActiveRealms replaces the active realm list.
func (c *Client) NexusReplaceActiveRealms(ctx context.Context, realmIDs []string) error {
	return requestWithoutResult(c, ctx, http.MethodPut, "service/rest/v1/security/realms/active", realmIDs, http.StatusNoContent)
}

// NexusGetAnonymousSettings reads Nexus-compatible anonymous access settings.
func (c *Client) NexusGetAnonymousSettings(ctx context.Context) (*NexusAnonymousSettings, error) {
	result, err := request[NexusAnonymousSettings](c, ctx, http.MethodGet, "service/rest/v1/security/anonymous", nil, http.StatusOK)
	return &result, err
}

// NexusUpdateAnonymousSettings updates Nexus-compatible anonymous access settings.
func (c *Client) NexusUpdateAnonymousSettings(ctx context.Context, requestBody NexusAnonymousSettings) (*NexusAnonymousSettings, error) {
	result, err := request[NexusAnonymousSettings](c, ctx, http.MethodPut, "service/rest/v1/security/anonymous", requestBody, http.StatusOK)
	return &result, err
}

// NexusListContentSelectors lists Nexus-compatible content selectors.
func (c *Client) NexusListContentSelectors(ctx context.Context) ([]NexusContentSelector, error) {
	return request[[]NexusContentSelector](c, ctx, http.MethodGet, "service/rest/v1/security/content-selectors", nil, http.StatusOK)
}

// NexusCreateContentSelector creates a content selector.
func (c *Client) NexusCreateContentSelector(ctx context.Context, requestBody NexusContentSelector) error {
	return requestWithoutResult(c, ctx, http.MethodPost, "service/rest/v1/security/content-selectors", requestBody, http.StatusNoContent)
}

// NexusGetContentSelector reads a content selector.
func (c *Client) NexusGetContentSelector(ctx context.Context, name string) (*NexusContentSelector, error) {
	result, err := request[NexusContentSelector](c, ctx, http.MethodGet, "service/rest/v1/security/content-selectors/"+url.PathEscape(name), nil, http.StatusOK)
	return &result, err
}

// NexusUpdateContentSelector updates a content selector.
func (c *Client) NexusUpdateContentSelector(ctx context.Context, name string, requestBody NexusContentSelector) error {
	return requestWithoutResult(c, ctx, http.MethodPut, "service/rest/v1/security/content-selectors/"+url.PathEscape(name), requestBody, http.StatusNoContent)
}

// NexusDeleteContentSelector deletes a content selector.
func (c *Client) NexusDeleteContentSelector(ctx context.Context, name string) error {
	return requestWithoutResult(c, ctx, http.MethodDelete, "service/rest/v1/security/content-selectors/"+url.PathEscape(name), nil, http.StatusNoContent)
}

// NexusListApiKeysParams contains API-key filters.
type NexusListApiKeysParams struct {
	Domain      *string
	OwnerSource *string
	OwnerUserID *string
}

// NexusListApiKeys lists Nexus-compatible API-key metadata.
func (c *Client) NexusListApiKeys(ctx context.Context, params NexusListApiKeysParams) ([]NexusApiKey, error) {
	query := url.Values{}
	addQuery(query, "domain", params.Domain)
	addQuery(query, "ownerSource", params.OwnerSource)
	addQuery(query, "ownerUserId", params.OwnerUserID)
	return request[[]NexusApiKey](c, ctx, http.MethodGet, queryPath("service/rest/v1/security/api-keys", query), nil, http.StatusOK)
}

// NexusCreateApiKey creates an API key.
func (c *Client) NexusCreateApiKey(ctx context.Context, requestBody NexusApiKeyCommand) (*NexusCreatedApiKey, error) {
	result, err := request[NexusCreatedApiKey](c, ctx, http.MethodPost, "service/rest/v1/security/api-keys", requestBody, http.StatusOK)
	return &result, err
}

// NexusListCurrentApiKeys lists API-key metadata owned by the current user.
func (c *Client) NexusListCurrentApiKeys(ctx context.Context) ([]NexusApiKey, error) {
	return request[[]NexusApiKey](c, ctx, http.MethodGet, "service/rest/v1/security/api-keys/current", nil, http.StatusOK)
}

// NexusCreateCurrentApiKey creates an API key for the current user.
func (c *Client) NexusCreateCurrentApiKey(ctx context.Context, requestBody *NexusApiKeyCommand) (*NexusCreatedApiKey, error) {
	result, err := request[NexusCreatedApiKey](c, ctx, http.MethodPost, "service/rest/v1/security/api-keys/current", requestBody, http.StatusOK)
	return &result, err
}

// NexusGetApiKey reads API-key metadata.
func (c *Client) NexusGetApiKey(ctx context.Context, id int64) (*NexusApiKey, error) {
	result, err := request[NexusApiKey](c, ctx, http.MethodGet, fmt.Sprintf("service/rest/v1/security/api-keys/%d", id), nil, http.StatusOK)
	return &result, err
}

// NexusDeleteApiKey deletes an API key.
func (c *Client) NexusDeleteApiKey(ctx context.Context, id int64) error {
	return requestWithoutResult(c, ctx, http.MethodDelete, fmt.Sprintf("service/rest/v1/security/api-keys/%d", id), nil, http.StatusNoContent)
}

// NexusResetApiKey rotates an API key.
func (c *Client) NexusResetApiKey(ctx context.Context, id int64) (*NexusCreatedApiKey, error) {
	path := fmt.Sprintf("service/rest/v1/security/api-keys/%d/reset", id)
	result, err := request[NexusCreatedApiKey](c, ctx, http.MethodPost, path, nil, http.StatusOK)
	return &result, err
}

// NexusDeleteCurrentApiKey deletes an API key owned by the current user.
func (c *Client) NexusDeleteCurrentApiKey(ctx context.Context, id int64) error {
	return requestWithoutResult(c, ctx, http.MethodDelete, fmt.Sprintf("service/rest/v1/security/api-keys/current/%d", id), nil, http.StatusNoContent)
}

// NexusResetCurrentApiKey rotates an API key owned by the current user.
func (c *Client) NexusResetCurrentApiKey(ctx context.Context, id int64) (*NexusCreatedApiKey, error) {
	path := fmt.Sprintf("service/rest/v1/security/api-keys/current/%d/reset", id)
	result, err := request[NexusCreatedApiKey](c, ctx, http.MethodPost, path, nil, http.StatusOK)
	return &result, err
}
