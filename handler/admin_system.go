// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package handler

import (
	"net/http"
	"time"

	"github.com/woodchen-ink/go-web-utils/resputil"

	"github.com/pi0n00r/jmapelle/service"
)

// System: GET /api/admin/system — version, database, master key and environment. Admins only.
func (h *Admin) System(w http.ResponseWriter, r *http.Request) {
	info, err := h.SystemSvc.Info(&actor(r).User)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	resputil.OK(w, info)
}

// ConfirmMasterKeyBackup: POST /api/admin/system/master-key-backup with {} — the admin
// confirms GATEWAY_MASTER_KEY is stored somewhere safe.
func (h *Admin) ConfirmMasterKeyBackup(w http.ResponseWriter, r *http.Request) {
	at, err := h.SystemSvc.ConfirmMasterKeyBackup(&actor(r).User)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	resputil.OK(w, struct {
		BackupConfirmedAt time.Time `json:"backupConfirmedAt"`
	}{at})
}

// ListTasks: GET /api/admin/system/tasks — background jobs and their recent runs. Admins only.
func (h *Admin) ListTasks(w http.ResponseWriter, r *http.Request) {
	if !service.IsAdmin(&actor(r).User) {
		h.fail(w, r, service.ErrForbidden)
		return
	}
	resputil.OK(w, h.Tasks.List())
}

// RunTask: POST /api/admin/system/tasks/{name}/run — run a job now and wait for it.
func (h *Admin) RunTask(w http.ResponseWriter, r *http.Request) {
	if !service.IsAdmin(&actor(r).User) {
		h.fail(w, r, service.ErrForbidden)
		return
	}
	run, err := h.Tasks.RunNow(r.PathValue("name"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	resputil.OK(w, run)
}
