package tests

import (
	"testing"

	commonauth "github.com/thetroott/troott-common-go/auth"
	commontypes "github.com/thetroott/troott-common-go/types"
	"github.com/golang-jwt/jwt/v5"
)

func TestVerifyJWTAndAPIKeyFallback(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"id": "user-1"})
	signed, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	verified := commonauth.VerifyJWT(commontypes.VerifyJWTDTO{Token: signed, Secret: "secret"})
	if verified.Error || verified.Data == nil {
		t.Fatalf("unexpected verification result: %#v", verified)
	}
	fallback := commonauth.VerifyJWT(commontypes.VerifyJWTDTO{Token: "api-key", Secret: "secret", IsAPIKey: true})
	if fallback.Error || fallback.Data != "api-key" {
		t.Fatalf("unexpected API key fallback: %#v", fallback)
	}
}

func TestPermit(t *testing.T) {
	allowed := commonauth.Permit(commontypes.PermitOptions{
		Group: "user", Actions: []string{"read"}, Roles: []string{"admin"}, UserType: "admin",
		UserPermissions: []commontypes.UserPermission{{Group: "user", Actions: []string{"read"}}},
	})
	if !allowed {
		t.Fatal("expected permission to be granted")
	}
}
