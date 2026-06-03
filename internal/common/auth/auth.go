package auth

type UserType string

const (
	UserTypePatient   UserType = "patient"
	UserTypeTherapist UserType = "therapist"
	UserTypeAdmin     UserType = "admin"
)

const (
	RolePatient    = "patient"
	RoleTherapist  = "therapist"
	RoleAdmin      = "admin"
	RoleSuperAdmin = "super_admin"
)

type AuthUser struct {
	UserID      string   `json:"user_id"`
	UserType    UserType `json:"user_type"`
	SessionID   string   `json:"session_id,omitempty"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

func (u *AuthUser) IsPatient() bool {
	return u != nil && u.UserType == UserTypePatient
}

func (u *AuthUser) IsTherapist() bool {
	return u != nil && u.UserType == UserTypeTherapist
}

func (u *AuthUser) IsAdminUser() bool {
	return u != nil && u.UserType == UserTypeAdmin
}

func (u *AuthUser) HasRole(role string) bool {
	if u == nil {
		return false
	}

	for _, userRole := range u.Roles {
		if userRole == role {
			return true
		}
	}

	return false
}

func (u *AuthUser) HasAnyRole(roles ...string) bool {
	if u == nil {
		return false
	}

	for _, role := range roles {
		if u.HasRole(role) {
			return true
		}
	}

	return false
}

func (u *AuthUser) HasPermission(permission string) bool {
	if u == nil {
		return false
	}

	for _, userPermission := range u.Permissions {
		if userPermission == permission {
			return true
		}
	}

	return false
}

func (u *AuthUser) HasAnyPermission(permissions ...string) bool {
	if u == nil {
		return false
	}

	for _, permission := range permissions {
		if u.HasPermission(permission) {
			return true
		}
	}

	return false
}