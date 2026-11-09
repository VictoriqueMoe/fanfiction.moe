package role

type Role string

const (
	RoleSuperAdmin Role = "super_admin"
	RoleAdmin      Role = "admin"
	RoleModerator  Role = "moderator"
	RoleWrangler   Role = "wrangler"
)

func (r Role) IsSiteStaff() bool {
	return r == RoleSuperAdmin || r == RoleAdmin || r == RoleModerator
}

func (r Role) Rank() int {
	switch r {
	case RoleSuperAdmin:
		return 3
	case RoleAdmin:
		return 2
	case RoleModerator, RoleWrangler:
		return 1
	default:
		return 0
	}
}
