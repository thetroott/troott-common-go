package middleware

import (
	commonauth "github.com/thetroott/troott-common-go/auth"
	commontypes "github.com/thetroott/troott-common-go/types"
)

func Protect(token string, secret string) commontypes.VerifyJWTResult {
	return commonauth.Protect(token, secret)
}

func Permit(data commontypes.PermitOptions) bool {
	return commonauth.Permit(data)
}
