package domain

const (
	PermissionOrganizationRead   = "organization:read"
	PermissionOrganizationWrite  = "organization:write"
	PermissionUsersRead          = "users:read"
	PermissionUsersWrite         = "users:write"
	PermissionInvitationsWrite   = "invitations:write"
	PermissionBillingRead        = "billing:read"
	PermissionBillingWrite       = "billing:write"
	PermissionFeatureFlagsRead   = "feature_flags:read"
	PermissionFeatureFlagsWrite  = "feature_flags:write"
	PermissionAuditLogsRead      = "audit_logs:read"
	PermissionWebhookEndpointsRW = "webhooks:write"
)

func RolePermissions(role Role) map[string]struct{} {
	permissions := map[string]struct{}{}

	assign := func(values ...string) {
		for _, value := range values {
			permissions[value] = struct{}{}
		}
	}

	switch role {
	case RoleAdmin:
		assign(
			PermissionOrganizationRead,
			PermissionOrganizationWrite,
			PermissionUsersRead,
			PermissionUsersWrite,
			PermissionInvitationsWrite,
			PermissionBillingRead,
			PermissionBillingWrite,
			PermissionFeatureFlagsRead,
			PermissionFeatureFlagsWrite,
			PermissionAuditLogsRead,
			PermissionWebhookEndpointsRW,
		)
	case RoleStaff:
		assign(
			PermissionOrganizationRead,
			PermissionUsersRead,
			PermissionInvitationsWrite,
			PermissionBillingRead,
			PermissionFeatureFlagsRead,
		)
	case RoleViewer:
		assign(
			PermissionOrganizationRead,
			PermissionUsersRead,
			PermissionBillingRead,
			PermissionFeatureFlagsRead,
		)
	}

	return permissions
}
