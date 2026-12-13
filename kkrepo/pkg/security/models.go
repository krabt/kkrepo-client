package security

import "time"

// ErrorResponse models the ErrorResponse API object.
type ErrorResponse struct {
	Status  *int    `json:"status,omitempty"`
	Error   *string `json:"error,omitempty"`
	Message *string `json:"message,omitempty"`
}

// AdminBootstrapStatus models the AdminBootstrapStatus API object.
type AdminBootstrapStatus struct {
	Required               bool   `json:"required"`
	Source                 string `json:"source"`
	UserId                 string `json:"userId"`
	RoleId                 string `json:"roleId"`
	MinPasswordLength      int    `json:"minPasswordLength"`
	AnonymousAccessEnabled bool   `json:"anonymousAccessEnabled"`
}

// AdminBootstrapCommand models the AdminBootstrapCommand API object.
type AdminBootstrapCommand struct {
	Password               string `json:"password"`
	PasswordConfirm        string `json:"passwordConfirm"`
	AnonymousAccessEnabled *bool  `json:"anonymousAccessEnabled,omitempty"`
}

// UiContext models the UiContext API object.
type UiContext struct {
	Bootstrap   AdminBootstrapStatus `json:"bootstrap"`
	Session     *SessionView         `json:"session,omitempty"`
	Permissions []string             `json:"permissions"`
}

// SessionView models the SessionView API object.
type SessionView struct {
	Source   *string  `json:"source,omitempty"`
	UserId   *string  `json:"userId,omitempty"`
	RealmId  *string  `json:"realmId,omitempty"`
	ApiKeyId *int64   `json:"apiKeyId,omitempty"`
	Roles    []string `json:"roles,omitempty"`
}

// SecuritySummary models the SecuritySummary API object.
type SecuritySummary struct {
	Users        *int `json:"users,omitempty"`
	Roles        *int `json:"roles,omitempty"`
	Privileges   *int `json:"privileges,omitempty"`
	ActiveRealms *int `json:"activeRealms,omitempty"`
	ApiKeys      *int `json:"apiKeys,omitempty"`
}

// ContentSelectorOptions models the ContentSelectorOptions API object.
type ContentSelectorOptions struct {
	Permissions  *map[string]bool                  `json:"permissions,omitempty"`
	Repositories []ContentSelectorRepositoryOption `json:"repositories,omitempty"`
	UsedBy       *map[string][]string              `json:"usedBy,omitempty"`
}

// ContentSelectorRepositoryOption models the ContentSelectorRepositoryOption API object.
type ContentSelectorRepositoryOption struct {
	Name   *string `json:"name,omitempty"`
	Format *string `json:"format,omitempty"`
	Type   *string `json:"type,omitempty"`
}

// ContentSelectorPreviewCommand models the ContentSelectorPreviewCommand API object.
type ContentSelectorPreviewCommand struct {
	Repository string `json:"repository"`
	Type       string `json:"type"`
	Expression string `json:"expression"`
}

// ContentSelectorPreviewResult models the ContentSelectorPreviewResult API object.
type ContentSelectorPreviewResult struct {
	Total      *int                          `json:"total,omitempty"`
	Results    []ContentSelectorPreviewAsset `json:"results,omitempty"`
	Truncated  *bool                         `json:"truncated,omitempty"`
	TotalExact *bool                         `json:"totalExact,omitempty"`
	Scanned    *int                          `json:"scanned,omitempty"`
}

// ContentSelectorPreviewAsset models the ContentSelectorPreviewAsset API object.
type ContentSelectorPreviewAsset struct {
	Id                       *string    `json:"id,omitempty"`
	Name                     *string    `json:"name,omitempty"`
	Format                   *string    `json:"format,omitempty"`
	ContentType              *string    `json:"contentType,omitempty"`
	Size                     *int64     `json:"size,omitempty"`
	RepositoryName           *string    `json:"repositoryName,omitempty"`
	ContainingRepositoryName *string    `json:"containingRepositoryName,omitempty"`
	ComponentId              *string    `json:"componentId,omitempty"`
	BlobUpdated              *time.Time `json:"blobUpdated,omitempty"`
	LastDownloaded           *time.Time `json:"lastDownloaded,omitempty"`
}

// LoginOptions models the LoginOptions API object.
type LoginOptions struct {
	OidcEnabled bool `json:"oidcEnabled"`
	LdapEnabled bool `json:"ldapEnabled"`
}

// LoginCommand models the LoginCommand API object.
type LoginCommand struct {
	Username string  `json:"username"`
	Password string  `json:"password"`
	ReturnTo *string `json:"returnTo,omitempty"`
}

// LoginResult models the LoginResult API object.
type LoginResult struct {
	ReturnTo *string `json:"returnTo,omitempty"`
}

// UserCommand models the UserCommand API object.
type UserCommand struct {
	Source       *string         `json:"source,omitempty"`
	UserId       *string         `json:"userId,omitempty"`
	FirstName    *string         `json:"firstName,omitempty"`
	LastName     *string         `json:"lastName,omitempty"`
	Email        *string         `json:"email,omitempty"`
	Password     *string         `json:"password,omitempty"`
	PasswordHash *string         `json:"passwordHash,omitempty"`
	Status       *string         `json:"status,omitempty"`
	ExternalId   *string         `json:"externalId,omitempty"`
	Roles        []string        `json:"roles,omitempty"`
	Attributes   *map[string]any `json:"attributes,omitempty"`
}

// UserView models the UserView API object.
type UserView struct {
	Id            *int64          `json:"id,omitempty"`
	Source        *string         `json:"source,omitempty"`
	UserId        *string         `json:"userId,omitempty"`
	FirstName     *string         `json:"firstName,omitempty"`
	LastName      *string         `json:"lastName,omitempty"`
	Email         *string         `json:"email,omitempty"`
	Status        *string         `json:"status,omitempty"`
	ExternalId    *string         `json:"externalId,omitempty"`
	External      *bool           `json:"external,omitempty"`
	Roles         []string        `json:"roles,omitempty"`
	Attributes    *map[string]any `json:"attributes,omitempty"`
	ExternalRoles []string        `json:"externalRoles,omitempty"`
}

// ExternalRoleMapping models the ExternalRoleMapping API object.
type ExternalRoleMapping struct {
	RealmId      *string `json:"realmId,omitempty"`
	ExternalName *string `json:"externalName,omitempty"`
}

// RoleCommand models the RoleCommand API object.
type RoleCommand struct {
	RoleId           *string               `json:"roleId,omitempty"`
	Source           *string               `json:"source,omitempty"`
	Name             *string               `json:"name,omitempty"`
	Description      *string               `json:"description,omitempty"`
	ReadOnly         *bool                 `json:"readOnly,omitempty"`
	Privileges       []string              `json:"privileges,omitempty"`
	Roles            []string              `json:"roles,omitempty"`
	Attributes       *map[string]any       `json:"attributes,omitempty"`
	ExternalMappings []ExternalRoleMapping `json:"externalMappings,omitempty"`
}

// RoleView models the RoleView API object.
type RoleView struct {
	RoleId           *string               `json:"roleId,omitempty"`
	Source           *string               `json:"source,omitempty"`
	Name             *string               `json:"name,omitempty"`
	Description      *string               `json:"description,omitempty"`
	ReadOnly         *bool                 `json:"readOnly,omitempty"`
	Privileges       []string              `json:"privileges,omitempty"`
	Roles            []string              `json:"roles,omitempty"`
	Attributes       *map[string]any       `json:"attributes,omitempty"`
	ExternalMappings []ExternalRoleMapping `json:"externalMappings,omitempty"`
}

// PrivilegeCommand models the PrivilegeCommand API object.
type PrivilegeCommand struct {
	PrivilegeId *string         `json:"privilegeId,omitempty"`
	Name        *string         `json:"name,omitempty"`
	Description *string         `json:"description,omitempty"`
	Type        *string         `json:"type,omitempty"`
	ReadOnly    *bool           `json:"readOnly,omitempty"`
	Properties  *map[string]any `json:"properties,omitempty"`
}

// PrivilegeView models the PrivilegeView API object.
type PrivilegeView struct {
	PrivilegeId *string         `json:"privilegeId,omitempty"`
	Name        *string         `json:"name,omitempty"`
	Description *string         `json:"description,omitempty"`
	Type        *string         `json:"type,omitempty"`
	ReadOnly    *bool           `json:"readOnly,omitempty"`
	Properties  *map[string]any `json:"properties,omitempty"`
	Permission  *string         `json:"permission,omitempty"`
}

// RealmCommand models the RealmCommand API object.
type RealmCommand struct {
	RealmId    *string         `json:"realmId,omitempty"`
	Type       *string         `json:"type,omitempty"`
	Name       *string         `json:"name,omitempty"`
	Enabled    *bool           `json:"enabled,omitempty"`
	Priority   *int            `json:"priority,omitempty"`
	Attributes *map[string]any `json:"attributes,omitempty"`
}

// RealmView models the RealmView API object.
type RealmView struct {
	Id         *int64          `json:"id,omitempty"`
	RealmId    *string         `json:"realmId,omitempty"`
	Type       *string         `json:"type,omitempty"`
	Name       *string         `json:"name,omitempty"`
	Enabled    *bool           `json:"enabled,omitempty"`
	Priority   *int            `json:"priority,omitempty"`
	Attributes *map[string]any `json:"attributes,omitempty"`
}

// LdapSettings models the LdapSettings API object.
type LdapSettings struct {
	RealmId                   *string         `json:"realmId,omitempty"`
	Type                      *string         `json:"type,omitempty"`
	Name                      *string         `json:"name,omitempty"`
	Enabled                   *bool           `json:"enabled,omitempty"`
	Priority                  *int            `json:"priority,omitempty"`
	Source                    *string         `json:"source,omitempty"`
	Url                       *string         `json:"url,omitempty"`
	Protocol                  *string         `json:"protocol,omitempty"`
	Host                      *string         `json:"host,omitempty"`
	Port                      *int            `json:"port,omitempty"`
	UseTrustStore             *bool           `json:"useTrustStore,omitempty"`
	SearchBase                *string         `json:"searchBase,omitempty"`
	AuthScheme                *string         `json:"authScheme,omitempty"`
	AuthRealm                 *string         `json:"authRealm,omitempty"`
	AuthUsername              *string         `json:"authUsername,omitempty"`
	AuthPassword              *string         `json:"authPassword,omitempty"`
	ConnectionTimeout         *int            `json:"connectionTimeout,omitempty"`
	ConnectionRetryDelay      *int            `json:"connectionRetryDelay,omitempty"`
	MaxIncidentsCount         *int            `json:"maxIncidentsCount,omitempty"`
	UserBaseDn                *string         `json:"userBaseDn,omitempty"`
	UserSubtree               *bool           `json:"userSubtree,omitempty"`
	UserObjectClass           *string         `json:"userObjectClass,omitempty"`
	UserLdapFilter            *string         `json:"userLdapFilter,omitempty"`
	UserIdAttribute           *string         `json:"userIdAttribute,omitempty"`
	UserRealNameAttribute     *string         `json:"userRealNameAttribute,omitempty"`
	UserMemberOfAttribute     *string         `json:"userMemberOfAttribute,omitempty"`
	UserEmailAddressAttribute *string         `json:"userEmailAddressAttribute,omitempty"`
	UserPasswordAttribute     *string         `json:"userPasswordAttribute,omitempty"`
	LdapGroupsAsRoles         *bool           `json:"ldapGroupsAsRoles,omitempty"`
	GroupType                 *string         `json:"groupType,omitempty"`
	GroupBaseDn               *string         `json:"groupBaseDn,omitempty"`
	GroupSubtree              *bool           `json:"groupSubtree,omitempty"`
	GroupIdAttribute          *string         `json:"groupIdAttribute,omitempty"`
	GroupMemberAttribute      *string         `json:"groupMemberAttribute,omitempty"`
	GroupMemberFormat         *string         `json:"groupMemberFormat,omitempty"`
	GroupObjectClass          *string         `json:"groupObjectClass,omitempty"`
	Attributes                *map[string]any `json:"attributes,omitempty"`
}

// OidcSettings models the OidcSettings API object.
type OidcSettings struct {
	RealmId               *string         `json:"realmId,omitempty"`
	Type                  *string         `json:"type,omitempty"`
	Name                  *string         `json:"name,omitempty"`
	Enabled               *bool           `json:"enabled,omitempty"`
	Priority              *int            `json:"priority,omitempty"`
	Source                *string         `json:"source,omitempty"`
	Issuer                *string         `json:"issuer,omitempty"`
	IssuerUri             *string         `json:"issuerUri,omitempty"`
	JwksUri               *string         `json:"jwksUri,omitempty"`
	Audience              *string         `json:"audience,omitempty"`
	ClientId              *string         `json:"clientId,omitempty"`
	ClientSecret          *string         `json:"clientSecret,omitempty"`
	AuthorizationEndpoint *string         `json:"authorizationEndpoint,omitempty"`
	TokenEndpoint         *string         `json:"tokenEndpoint,omitempty"`
	RedirectUri           *string         `json:"redirectUri,omitempty"`
	Scopes                *string         `json:"scopes,omitempty"`
	UserIdClaim           *string         `json:"userIdClaim,omitempty"`
	FirstNameClaim        *string         `json:"firstNameClaim,omitempty"`
	LastNameClaim         *string         `json:"lastNameClaim,omitempty"`
	EmailClaim            *string         `json:"emailClaim,omitempty"`
	GroupsClaim           *string         `json:"groupsClaim,omitempty"`
	RolesClaim            *string         `json:"rolesClaim,omitempty"`
	ClockSkewSeconds      *int            `json:"clockSkewSeconds,omitempty"`
	JwksCacheSeconds      *int            `json:"jwksCacheSeconds,omitempty"`
	Attributes            *map[string]any `json:"attributes,omitempty"`
}

// AnonymousSettingsCommand models the AnonymousSettingsCommand API object.
type AnonymousSettingsCommand struct {
	Enabled    *bool   `json:"enabled,omitempty"`
	UserSource *string `json:"userSource,omitempty"`
	UserId     *string `json:"userId,omitempty"`
	RealmName  *string `json:"realmName,omitempty"`
}

// AnonymousAccountCommand models the AnonymousAccountCommand API object.
type AnonymousAccountCommand struct {
	Enabled bool   `json:"enabled"`
	UserId  string `json:"userId"`
}

// AnonymousSettings models the AnonymousSettings API object.
type AnonymousSettings struct {
	Enabled    *bool   `json:"enabled,omitempty"`
	UserSource *string `json:"userSource,omitempty"`
	UserId     *string `json:"userId,omitempty"`
	RealmName  *string `json:"realmName,omitempty"`
}

// ApiKeyCommand models the ApiKeyCommand API object.
type ApiKeyCommand struct {
	Domain           *string  `json:"domain,omitempty"`
	OwnerSource      *string  `json:"ownerSource,omitempty"`
	OwnerUserId      *string  `json:"ownerUserId,omitempty"`
	DisplayName      *string  `json:"displayName,omitempty"`
	Status           *string  `json:"status,omitempty"`
	Scopes           []string `json:"scopes,omitempty"`
	ExpiresAt        *string  `json:"expiresAt,omitempty"`
	EncryptedPayload *string  `json:"encryptedPayload,omitempty"`
	ApiKeyHash       *string  `json:"apiKeyHash,omitempty"`
}

// ApiKeyView models the ApiKeyView API object.
type ApiKeyView struct {
	Id          *int64   `json:"id,omitempty"`
	Domain      *string  `json:"domain,omitempty"`
	OwnerSource *string  `json:"ownerSource,omitempty"`
	OwnerUserId *string  `json:"ownerUserId,omitempty"`
	DisplayName *string  `json:"displayName,omitempty"`
	Status      *string  `json:"status,omitempty"`
	TokenPrefix *string  `json:"tokenPrefix,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
	CreatedAt   *string  `json:"createdAt,omitempty"`
	UpdatedAt   *string  `json:"updatedAt,omitempty"`
	ExpiresAt   *string  `json:"expiresAt,omitempty"`
	LastUsedAt  *string  `json:"lastUsedAt,omitempty"`
}

// CreatedApiKey models the CreatedApiKey API object.
type CreatedApiKey struct {
	ApiKey *ApiKeyView `json:"apiKey,omitempty"`
	Token  *string     `json:"token,omitempty"`
}

// AuditLogPage models the AuditLogPage API object.
type AuditLogPage struct {
	Total *int64          `json:"total,omitempty"`
	Page  *int            `json:"page,omitempty"`
	Size  *int            `json:"size,omitempty"`
	Items []AuditLogEntry `json:"items,omitempty"`
}

// AuditLogEntry models the AuditLogEntry API object.
type AuditLogEntry struct {
	Id            *int64          `json:"id,omitempty"`
	OccurredAt    *string         `json:"occurredAt,omitempty"`
	ActorSource   *string         `json:"actorSource,omitempty"`
	ActorUserId   *string         `json:"actorUserId,omitempty"`
	ActorRealmId  *string         `json:"actorRealmId,omitempty"`
	ActorApiKeyId *int64          `json:"actorApiKeyId,omitempty"`
	RemoteAddr    *string         `json:"remoteAddr,omitempty"`
	Method        *string         `json:"method,omitempty"`
	Path          *string         `json:"path,omitempty"`
	Permission    *string         `json:"permission,omitempty"`
	Status        *int            `json:"status,omitempty"`
	Outcome       *string         `json:"outcome,omitempty"`
	Details       *map[string]any `json:"details,omitempty"`
}

// NexusUser models the NexusUser API object.
type NexusUser struct {
	UserId        *string  `json:"userId,omitempty"`
	FirstName     *string  `json:"firstName,omitempty"`
	LastName      *string  `json:"lastName,omitempty"`
	EmailAddress  *string  `json:"emailAddress,omitempty"`
	Source        *string  `json:"source,omitempty"`
	Status        *string  `json:"status,omitempty"`
	ReadOnly      *bool    `json:"readOnly,omitempty"`
	Roles         []string `json:"roles,omitempty"`
	ExternalRoles []string `json:"externalRoles,omitempty"`
}

// NexusCreateUser models the NexusCreateUser API object.
type NexusCreateUser struct {
	UserId       string   `json:"userId"`
	FirstName    *string  `json:"firstName,omitempty"`
	LastName     *string  `json:"lastName,omitempty"`
	EmailAddress *string  `json:"emailAddress,omitempty"`
	Password     string   `json:"password"`
	Status       *string  `json:"status,omitempty"`
	Roles        []string `json:"roles,omitempty"`
}

// NexusUserSource models the NexusUserSource API object.
type NexusUserSource struct {
	Id   *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

// NexusRole models the NexusRole API object.
type NexusRole struct {
	Id          *string  `json:"id,omitempty"`
	Source      *string  `json:"source,omitempty"`
	Name        *string  `json:"name,omitempty"`
	Description *string  `json:"description,omitempty"`
	Privileges  []string `json:"privileges,omitempty"`
	Roles       []string `json:"roles,omitempty"`
}

// NexusPrivilege models the NexusPrivilege API object.
type NexusPrivilege struct {
	Type            *string         `json:"type,omitempty"`
	Name            *string         `json:"name,omitempty"`
	Description     *string         `json:"description,omitempty"`
	ReadOnly        *bool           `json:"readOnly,omitempty"`
	Pattern         *string         `json:"pattern,omitempty"`
	Domain          *string         `json:"domain,omitempty"`
	Actions         []string        `json:"actions,omitempty"`
	Format          *string         `json:"format,omitempty"`
	Repository      *string         `json:"repository,omitempty"`
	ContentSelector *string         `json:"contentSelector,omitempty"`
	Properties      *map[string]any `json:"properties,omitempty"`
	Permission      *string         `json:"permission,omitempty"`
}

// NexusRealm models the NexusRealm API object.
type NexusRealm struct {
	Id   *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

// NexusAnonymousSettings models the NexusAnonymousSettings API object.
type NexusAnonymousSettings struct {
	Enabled   *bool   `json:"enabled,omitempty"`
	UserId    *string `json:"userId,omitempty"`
	RealmName *string `json:"realmName,omitempty"`
}

// NexusContentSelector models the NexusContentSelector API object.
type NexusContentSelector struct {
	Name        *string `json:"name,omitempty"`
	Type        *string `json:"type,omitempty"`
	Description *string `json:"description,omitempty"`
	Expression  *string `json:"expression,omitempty"`
}

// NexusApiKeyCommand models the NexusApiKeyCommand API object.
type NexusApiKeyCommand struct {
	Domain           *string  `json:"domain,omitempty"`
	OwnerSource      *string  `json:"ownerSource,omitempty"`
	OwnerUserId      *string  `json:"ownerUserId,omitempty"`
	DisplayName      *string  `json:"displayName,omitempty"`
	Status           *string  `json:"status,omitempty"`
	Scopes           []string `json:"scopes,omitempty"`
	ExpiresAt        *string  `json:"expiresAt,omitempty"`
	EncryptedPayload *string  `json:"encryptedPayload,omitempty"`
	ApiKeyHash       *string  `json:"apiKeyHash,omitempty"`
}

// NexusApiKey models the NexusApiKey API object.
type NexusApiKey struct {
	Id          *int64   `json:"id,omitempty"`
	Domain      *string  `json:"domain,omitempty"`
	OwnerSource *string  `json:"ownerSource,omitempty"`
	OwnerUserId *string  `json:"ownerUserId,omitempty"`
	DisplayName *string  `json:"displayName,omitempty"`
	Status      *string  `json:"status,omitempty"`
	TokenPrefix *string  `json:"tokenPrefix,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
	CreatedAt   *string  `json:"createdAt,omitempty"`
	UpdatedAt   *string  `json:"updatedAt,omitempty"`
	ExpiresAt   *string  `json:"expiresAt,omitempty"`
	LastUsedAt  *string  `json:"lastUsedAt,omitempty"`
}

// NexusCreatedApiKey models the NexusCreatedApiKey API object.
type NexusCreatedApiKey struct {
	ApiKey *NexusApiKey `json:"apiKey,omitempty"`
	Token  *string      `json:"token,omitempty"`
}
