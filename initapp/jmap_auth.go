// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package initapp

import (
	"net/http"

	"github.com/pi0n00r/jmapelle/service"
)

// jmapAuth adapts the Basic authenticator to jmapserver, naming the app password
// a request used so push subscriptions can be tied to it.
type jmapAuth struct{ *service.BasicAuthenticator }

// AuthenticateWithCredential implements jmapserver.CredentialAuthenticator.
func (a jmapAuth) AuthenticateWithCredential(r *http.Request) (string, string, error) {
	c, err := a.AuthenticateCredential(r)
	if err != nil {
		return "", "", err
	}
	return c.UserPublicID, c.AppPasswordID, nil
}
