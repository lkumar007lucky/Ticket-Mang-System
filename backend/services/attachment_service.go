package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"employee-support-portal/models"
	"employee-support-portal/repositories"
	"employee-support-portal/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

const maxAttachmentsPerTicket = 10

var allowedExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".pdf": true,
	".txt": true, ".log": true, ".csv": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true}

type AttachmentService struct {
	pool     *pgxpool.Pool
	tickets  *TicketService
	atts     repositories.AttachmentRepository
	notif    repositories.NotificationRepository
	dir      string
	maxBytes int64
}

// SanitizeFileName keeps only the base name and removes control characters.
func SanitizeFileName(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name)
	if len(name) > 200 {
		ext := filepath.Ext(name)
		name = name[:200-len(ext)] + ext
	}
	return strings.TrimSpace(name)
}

// ExtAllowed reports whether a file extension is on the upload whitelist.
func ExtAllowed(name string) bool { return allowedExt[strings.ToLower(filepath.Ext(name))] }

func (s *AttachmentService) Save(ctx context.Context, actor *models.User, ticketID int64, fh *multipart.FileHeader) (*models.Attachment, error) {
	t, err := s.tickets.Get(ctx, actor, ticketID)
	if err != nil {
		return nil, err
	}
	if t.Status == "CLOSED" || t.Status == "CANCELLED" {
		return nil, utils.Conflict(fmt.Sprintf("Files cannot be added to a %s ticket", t.Status))
	}
	name := SanitizeFileName(fh.Filename)
	if name == "" || !ExtAllowed(name) {
		return nil, utils.Validation(map[string]string{"file": "file type not allowed (png, jpg, gif, pdf, txt, log, csv, doc, docx, xls, xlsx)"})
	}
	if fh.Size <= 0 {
		return nil, utils.Validation(map[string]string{"file": "file is empty"})
	}
	if fh.Size > s.maxBytes {
		return nil, utils.NewError(413, "PAYLOAD_TOO_LARGE", fmt.Sprintf("File exceeds the %d MB limit", s.maxBytes>>20))
	}
	n, err := s.atts.Count(ctx, s.pool, ticketID)
	if err != nil {
		return nil, err
	}
	if n >= maxAttachmentsPerTicket {
		return nil, utils.Conflict(fmt.Sprintf("A ticket can have at most %d attachments", maxAttachmentsPerTicket))
	}

	rnd := make([]byte, 16)
	_, _ = rand.Read(rnd)
	stored := hex.EncodeToString(rnd) + strings.ToLower(filepath.Ext(name))
	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		return nil, err
	}
	src, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()
	dst, err := os.OpenFile(filepath.Join(s.dir, stored), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return nil, err
	}
	size, err := io.Copy(dst, io.LimitReader(src, s.maxBytes+1))
	_ = dst.Close()
	if err == nil && size > s.maxBytes {
		err = utils.NewError(413, "PAYLOAD_TOO_LARGE", "File too large")
	}
	if err != nil {
		_ = os.Remove(filepath.Join(s.dir, stored))
		return nil, err
	}
	ct := mime.TypeByExtension(filepath.Ext(stored))
	if ct == "" {
		ct = "application/octet-stream"
	}
	att := &models.Attachment{TicketID: ticketID, UploadedBy: actor.ID, FileName: name, StoredName: stored, ContentType: ct, SizeBytes: size}
	id, err := s.atts.Create(ctx, s.pool, att)
	if err != nil {
		_ = os.Remove(filepath.Join(s.dir, stored))
		return nil, err
	}
	other := t.CreatedBy
	if actor.ID == t.CreatedBy && t.AssignedTo != nil {
		other = *t.AssignedTo
	}
	if other != actor.ID {
		_ = s.notif.Create(ctx, s.pool, other, &t.ID, "NEW_ATTACHMENT", fmt.Sprintf("%s added a file to %s", actor.Name, t.TicketNumber))
	}
	return s.atts.Get(ctx, s.pool, ticketID, id)
}

func (s *AttachmentService) List(ctx context.Context, actor *models.User, ticketID int64) ([]models.Attachment, error) {
	if _, err := s.tickets.Get(ctx, actor, ticketID); err != nil {
		return nil, err
	}
	return s.atts.ListByTicket(ctx, s.pool, ticketID)
}

// Open returns the attachment metadata and absolute path after the access check.
func (s *AttachmentService) Open(ctx context.Context, actor *models.User, ticketID, id int64) (*models.Attachment, string, error) {
	if _, err := s.tickets.Get(ctx, actor, ticketID); err != nil {
		return nil, "", err
	}
	a, err := s.atts.Get(ctx, s.pool, ticketID, id)
	if err != nil {
		return nil, "", repositories.MapNotFound(err, "Attachment")
	}
	return a, filepath.Join(s.dir, a.StoredName), nil
}
