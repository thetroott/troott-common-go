package auth

import (
	"strings"

	commontypes "github.com/thetroott/troott-common-go/types"
	"github.com/golang-jwt/jwt/v5"
)

func VerifyJWT(data commontypes.VerifyJWTDTO) commontypes.VerifyJWTResult {
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(data.Token, claims, func(_ *jwt.Token) (any, error) {
		return []byte(data.Secret), nil
	})
	if err != nil || token == nil || !token.Valid {
		if data.IsAPIKey {
			return commontypes.VerifyJWTResult{Data: data.Token}
		}
		return commontypes.VerifyJWTResult{Error: true}
	}
	return commontypes.VerifyJWTResult{Data: claims}
}

func Protect(token string, secret string) commontypes.VerifyJWTResult {
	if strings.TrimSpace(token) == "" {
		return commontypes.VerifyJWTResult{Error: true}
	}
	return VerifyJWT(commontypes.VerifyJWTDTO{Token: token, Secret: secret, IsAPIKey: true})
}

func Permit(data commontypes.PermitOptions) bool {
	if data.Group == "" || len(data.Actions) == 0 || len(data.Roles) == 0 {
		return true
	}
	if !contains(data.Roles, data.UserType) {
		return false
	}
	for _, permission := range data.UserPermissions {
		if !strings.EqualFold(permission.Group, data.Group) {
			continue
		}
		for _, required := range data.Actions {
			if contains(permission.Actions, required) {
				return true
			}
		}
	}
	return false
}

func contains(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}
