// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package mail

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/pi0n00r/jmapelle/pkg/jmapserver"
	"github.com/pi0n00r/jmapelle/service/mailindex"
)

// emailCopy implements cross-account copy. It never guesses identity across
// accounts: the destination APPEND produces a new account-scoped JMAP Email ID.
func (s *Service) emailCopy(ctx context.Context, call *jmapserver.Call) (any, error) {
	var args struct {
		FromAccountID string  `json:"fromAccountId"`
		IfFromInState *string `json:"ifFromInState"`
		AccountID     string  `json:"accountId"`
		IfInState     *string `json:"ifInState"`
		Create        map[string]struct {
			ID         string           `json:"id"`
			MailboxIDs map[string]bool  `json:"mailboxIds"`
			Keywords   *map[string]bool `json:"keywords"`
			ReceivedAt *time.Time       `json:"receivedAt"`
		} `json:"create"`
		OnSuccessDestroyOriginal bool    `json:"onSuccessDestroyOriginal"`
		DestroyFromIfInState     *string `json:"destroyFromIfInState"`
	}
	if err := call.Decode(&args); err != nil {
		return nil, err
	}
	if args.FromAccountID == args.AccountID {
		return nil, jmapserver.InvalidArguments("fromAccountId and accountId must differ")
	}
	if len(args.Create) > jmapserver.MaxObjectsInSet {
		return nil, jmapserver.ErrRequestTooLarge
	}
	from, err := s.open(call, args.FromAccountID)
	if errors.Is(err, jmapserver.ErrAccountNotFound) {
		return nil, &jmapserver.MethodError{Type: "fromAccountNotFound"}
	}
	if errors.Is(err, jmapserver.ErrAccountNotSupportedByMethod) {
		return nil, &jmapserver.MethodError{Type: "fromAccountNotSupportedByMethod"}
	}
	if err != nil {
		return nil, err
	}
	to, err := s.open(call, args.AccountID)
	if err != nil {
		return nil, err
	}
	if err := checkState(args.IfFromInState, from.state(mailindex.TypeEmail)); err != nil {
		return nil, err
	}
	oldState := to.state(mailindex.TypeEmail)
	if err := checkState(args.IfInState, oldState); err != nil {
		return nil, err
	}
	if len(args.Create) > 0 {
		if err := to.online(); err != nil {
			return nil, err
		}
	}
	resolve, err := s.mailboxResolver(call, to)
	if err != nil {
		return nil, err
	}
	resp := newSetResponse(to.id, oldState)
	cids := make([]string, 0, len(args.Create))
	for cid := range args.Create {
		cids = append(cids, cid)
	}
	sort.Strings(cids)
	var destroy []string
	for _, cid := range cids {
		item := args.Create[cid]
		if item.ID == "" {
			resp.notCreated(cid, invalidProps("id is required", "id"))
			continue
		}
		id, ok := resolveID(call, item.ID)
		if !ok {
			resp.notCreated(cid, invalidProps("unknown source id", "id"))
			continue
		}
		msgs, err := loadMessages(from.idx, []string{id})
		if err != nil {
			return nil, err
		}
		m := msgs[id]
		if m == nil {
			resp.notCreated(cid, errNotFound)
			continue
		}
		mailboxID, more, se := targetMailboxes(to, item.MailboxIDs, resolve)
		if se != nil {
			resp.notCreated(cid, se)
			continue
		}
		kw := map[string]bool(mailindex.ParseKeywords(m.row.Keywords))
		if item.Keywords != nil {
			kw = *item.Keywords
		}
		if se := checkKeywords(kw); se != nil {
			resp.notCreated(cid, se)
			continue
		}
		received := m.row.ReceivedAt
		if item.ReceivedAt != nil {
			received = *item.ReceivedAt
		}
		raw, _, err := s.readBlob(ctx, call, from, blobIDMessage(id), jmapserver.MaxSizeUpload)
		if errors.Is(err, jmapserver.ErrBlobNotFound) {
			resp.notCreated(cid, errNotFound)
			continue
		}
		if err != nil {
			return nil, err
		}
		if len(raw) > jmapserver.MaxSizeUpload {
			resp.notCreated(cid, setErr("tooLarge", "source email exceeds destination limit"))
			continue
		}
		if err := s.store(ctx, call, to, resp, cid, mailboxID, more, raw, keywordList(kw), received); err != nil {
			return nil, err
		}
		if _, ok := resp.Created[cid]; ok {
			destroy = append(destroy, id)
		}
	}
	resp.NewState = to.state(mailindex.TypeEmail)
	if args.OnSuccessDestroyOriginal && len(destroy) > 0 {
		if err := checkState(args.DestroyFromIfInState, from.state(mailindex.TypeEmail)); err != nil {
			call.AddResponse("error", jmapserver.ErrStateMismatch)
		} else if err := from.online(); err != nil {
			call.AddResponse("error", err)
		} else {
			srcResp := newSetResponse(from.id, from.state(mailindex.TypeEmail))
			if err := s.destroyEmails(ctx, call, from, srcResp, destroy); err != nil {
				if _, ok := err.(*jmapserver.MethodError); ok {
					call.AddResponse("error", err)
				} else {
					call.AddResponse("error", jmapserver.ErrServerFail)
				}
			} else {
				srcResp.NewState = from.state(mailindex.TypeEmail)
				call.AddResponse("Email/set", srcResp)
			}
		}
	}
	return struct {
		FromAccountID string               `json:"fromAccountId"`
		AccountID     string               `json:"accountId"`
		OldState      string               `json:"oldState"`
		NewState      string               `json:"newState"`
		Created       map[string]any       `json:"created"`
		NotCreated    map[string]*SetError `json:"notCreated"`
	}{from.id, to.id, resp.OldState, resp.NewState, resp.Created, resp.NotCreated}, nil
}
