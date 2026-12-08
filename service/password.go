// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package service

import "github.com/pi0n00r/jmapelle/pkg/crypto"

func hashPassword(p string) (string, error) { return crypto.HashPassword(p) }

func checkPassword(p, hash string) bool {
	ok, err := crypto.VerifyPassword(p, hash)
	return err == nil && ok
}
