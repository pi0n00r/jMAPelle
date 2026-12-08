// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package service

import (
	"gorm.io/gorm"

	"github.com/pi0n00r/jmapelle/model"
)

// deleteAccountRows removes what gateway.sqlite keeps per JMAP account besides
// the upstream row (identities, submissions, their changelog), in tx.
func deleteAccountRows(tx *gorm.DB, accountIDs []string) error {
	if len(accountIDs) == 0 {
		return nil
	}
	for _, m := range []any{&model.Identity{}, &model.EmailSubmission{}, &model.ObjectChange{}, &model.ObjectChangeFloor{}} {
		if err := tx.Where("account_id IN ?", accountIDs).Delete(m).Error; err != nil {
			return err
		}
	}
	return nil
}
