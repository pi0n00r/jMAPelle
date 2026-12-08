// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package jmapserver

import (
	"context"
	"errors"
	"io"
)

// blobCopy creates destination-account upload blobs from source-account blobs.
// Each source read is authorized through the calling user's source account.
func (s *Server) blobCopy(ctx context.Context, call *Call) (any, error) {
	var args struct {
		FromAccountID string   `json:"fromAccountId"`
		AccountID     string   `json:"accountId"`
		BlobIDs       []string `json:"blobIds"`
	}
	if err := call.Decode(&args); err != nil {
		return nil, err
	}
	if args.FromAccountID == args.AccountID {
		return nil, InvalidArguments("fromAccountId and accountId must differ")
	}
	if args.BlobIDs == nil {
		return nil, InvalidArguments("blobIds is required")
	}
	if len(args.BlobIDs) > MaxObjectsInGet {
		return nil, ErrRequestTooLarge
	}
	if _, err := call.Account(args.FromAccountID); err != nil {
		if errors.Is(err, ErrAccountNotFound) {
			return nil, &MethodError{Type: "fromAccountNotFound"}
		}
		return nil, err
	}
	if _, err := call.Account(args.AccountID); err != nil {
		return nil, err
	}
	var copied map[string]string
	var notCopied map[string]map[string]string
	for _, blobID := range args.BlobIDs {
		if _, ok := copied[blobID]; ok {
			continue
		}
		if _, ok := notCopied[blobID]; ok {
			continue
		}
		blob, err := s.openBlob(ctx, call.UserID, args.FromAccountID, blobID)
		if errors.Is(err, ErrBlobNotFound) {
			if notCopied == nil {
				notCopied = map[string]map[string]string{}
			}
			notCopied[blobID] = map[string]string{"type": "notFound"}
			continue
		}
		if err != nil {
			if u, ok := errors.AsType[*UpstreamError](err); ok {
				return nil, ServerUnavailable(u)
			}
			return nil, err
		}
		if blob.Size > MaxSizeUpload {
			blob.Body.Close()
			if notCopied == nil {
				notCopied = map[string]map[string]string{}
			}
			notCopied[blobID] = map[string]string{"type": "tooLarge"}
			continue
		}
		typ := "application/octet-stream"
		if len(blobID) > 0 && blobID[0] == UploadPrefix {
			if meta, err := s.uploads.meta(blobID); err == nil {
				typ = meta.Type
			}
		}
		id, _, saveErr := s.uploads.save(UploadMeta{
			UserID: call.UserID, AccountID: args.AccountID, Type: typ,
		}, io.LimitReader(blob.Body, MaxSizeUpload+1))
		_ = blob.Body.Close()
		if errors.Is(saveErr, errUploadTooLarge) {
			if notCopied == nil {
				notCopied = map[string]map[string]string{}
			}
			notCopied[blobID] = map[string]string{"type": "tooLarge"}
			continue
		}
		if saveErr != nil {
			return nil, saveErr
		}
		if copied == nil {
			copied = map[string]string{}
		}
		copied[blobID] = id
	}
	return struct {
		FromAccountID string                       `json:"fromAccountId"`
		AccountID     string                       `json:"accountId"`
		Copied        map[string]string            `json:"copied"`
		NotCopied     map[string]map[string]string `json:"notCopied"`
	}{args.FromAccountID, args.AccountID, copied, notCopied}, nil
}
