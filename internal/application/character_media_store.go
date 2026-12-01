package application

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/media"
)

const MaxCharacterMediaBytes = 32 << 20

// Separate media revisions never increment the gameplay document revision.
// Slots are fixed and ordered, with one portrait and four images per text section.
type MediaSlot struct {
	Section  string `json:"section"`
	Position int    `json:"position"`
}

func (s MediaSlot) valid() bool {
	switch s.Section {
	case "portrait":
		return s.Position == 0
	case "biography", "appearance", "notes":
		return s.Position >= 0 && s.Position < 4
	default:
		return false
	}
}

type MediaAsset struct {
	MediaSlot
	ID     string `json:"id"`
	MIME   string `json:"mime"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Bytes  int    `json:"bytes"`
}

type MediaManifest struct {
	Version  int          `json:"version"`
	OwnerID  string       `json:"ownerId"`
	Revision string       `json:"revision"`
	Assets   []MediaAsset `json:"assets"`
}

type MediaMutation struct {
	Version  int    `json:"version"`
	Revision string `json:"revision"`
}

type CharacterMediaStore struct {
	db *sql.DB
}

func NewCharacterMediaStore(db *sql.DB) *CharacterMediaStore {
	return &CharacterMediaStore{db: db}
}

const mediaOwnerFilter = "character_id=$1 AND owner_id=$2 AND schema_version=5 AND jsonb_typeof(document->'starter')='object'"

func mediaQueryError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func mediaScope(owner, id string) bool {
	return builderID(owner) && apiCharacterID(id)
}

// CheckOwner is a cheap preflight before accepting or decoding a large upload.
// All reads and writes independently repeat the owner check in the database.
func (s *CharacterMediaStore) CheckOwner(ctx context.Context, owner, id string) error {
	if !mediaScope(owner, id) {
		return ErrInvalid
	}
	var one int
	return mediaQueryError(s.db.QueryRowContext(ctx, "SELECT 1 FROM characters WHERE "+mediaOwnerFilter, id, owner).Scan(&one))
}

func (s *CharacterMediaStore) Manifest(ctx context.Context, owner, id string) (MediaManifest, error) {
	if !mediaScope(owner, id) {
		return MediaManifest{}, ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return MediaManifest{}, err
	}
	defer tx.Rollback()
	var one int
	if err := tx.QueryRowContext(ctx, "SELECT 1 FROM characters WHERE "+mediaOwnerFilter, id, owner).Scan(&one); err != nil {
		return MediaManifest{}, mediaQueryError(err)
	}
	var rev int64
	if err := tx.QueryRowContext(ctx, "SELECT COALESCE((SELECT revision FROM character_media_state WHERE character_id=$1),0)", id).Scan(&rev); err != nil {
		return MediaManifest{}, err
	}
	out := MediaManifest{Version: 1, OwnerID: owner, Revision: strconv.FormatInt(rev, 10), Assets: []MediaAsset{}}
	rows, err := tx.QueryContext(ctx, "SELECT section,slot_index,asset_id,mime,width,height,octet_length(body) FROM character_media_assets WHERE character_id=$1 ORDER BY section,slot_index", id)
	if err != nil {
		return MediaManifest{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var a MediaAsset
		if err := rows.Scan(&a.Section, &a.Position, &a.ID, &a.MIME, &a.Width, &a.Height, &a.Bytes); err != nil {
			return MediaManifest{}, err
		}
		out.Assets = append(out.Assets, a)
	}
	if err := rows.Err(); err != nil {
		return MediaManifest{}, err
	}
	if err := tx.Commit(); err != nil {
		return MediaManifest{}, err
	}
	return out, nil
}

func validMediaID(id string) bool {
	b, err := hex.DecodeString(id)
	return err == nil && len(b) == 32 && hex.EncodeToString(b) == id
}

func (s *CharacterMediaStore) Read(ctx context.Context, owner, id, asset string) (media.Raster, error) {
	if !mediaScope(owner, id) || !validMediaID(asset) {
		return media.Raster{}, ErrInvalid
	}
	var r media.Raster
	err := s.db.QueryRowContext(ctx, "SELECT a.body,a.mime,a.width,a.height FROM character_media_assets a JOIN characters c ON c.character_id=a.character_id WHERE c.character_id=$1 AND c.owner_id=$2 AND c.schema_version=5 AND jsonb_typeof(c.document->'starter')='object' AND a.asset_id=$3", id, owner, asset).Scan(&r.Bytes, &r.MIME, &r.Width, &r.Height)
	return r, mediaQueryError(err)
}

// mediaChange locks the owning character row to serialize media mutations,
// not to change gameplay state. Receipts store only a hash and revision.
func (s *CharacterMediaStore) mediaChange(ctx context.Context, owner, id, op string, revision int64, slot MediaSlot, kind string, raw []byte) (MediaMutation, error) {
	if !mediaScope(owner, id) || !apiCharacterID(op) || revision < 0 || !slot.valid() || (kind != "put" && kind != "delete") {
		return MediaMutation{}, ErrInvalid
	}
	if kind == "put" && (len(raw) == 0 || len(raw) > media.MaxImageBytes) || kind == "delete" && len(raw) != 0 {
		return MediaMutation{}, ErrInvalid
	}
	// Own the caller bytes and hash exact input before normalization. The
	// same operation ID with different original bytes must be rejected.
	raw = bytes.Clone(raw)
	payload, err := json.Marshal(struct {
		Revision int64
		Slot     MediaSlot
		Kind     string
		Digest   [32]byte
	}{revision, slot, kind, sha256.Sum256(raw)})
	if err != nil {
		return MediaMutation{}, err
	}
	hash := sha256.Sum256(payload)
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return MediaMutation{}, err
	}
	defer tx.Rollback()
	var one int
	if err := tx.QueryRowContext(ctx, "SELECT 1 FROM characters WHERE "+mediaOwnerFilter+" FOR UPDATE", id, owner).Scan(&one); err != nil {
		return MediaMutation{}, mediaQueryError(err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO character_media_state(character_id,revision) VALUES ($1,0) ON CONFLICT DO NOTHING", id); err != nil {
		return MediaMutation{}, err
	}
	var oldHash []byte
	var oldRevision int64
	err = tx.QueryRowContext(ctx, "SELECT payload_hash,result_revision FROM character_media_receipts WHERE character_id=$1 AND operation_id=$2", id, op).Scan(&oldHash, &oldRevision)
	if err == nil {
		if !bytes.Equal(oldHash, hash[:]) {
			return MediaMutation{}, ErrOperationReuse
		}
		if err := tx.Commit(); err != nil {
			return MediaMutation{}, err
		}
		return MediaMutation{Version: 1, Revision: strconv.FormatInt(oldRevision, 10)}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return MediaMutation{}, err
	}
	var current int64
	if err := tx.QueryRowContext(ctx, "SELECT revision FROM character_media_state WHERE character_id=$1", id).Scan(&current); err != nil {
		return MediaMutation{}, err
	}
	if current != revision {
		return MediaMutation{}, Conflict{Revision: current}
	}
	if current == math.MaxInt64 {
		return MediaMutation{}, ErrInvalid
	}
	if kind == "put" {
		limit := media.AttachmentSide
		if slot.Section == "portrait" {
			limit = media.PortraitSide
		}
		r, err := media.NormalizeRasterFor(raw, limit)
		if err != nil {
			return MediaMutation{}, ErrInvalid
		}
		var used int64
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(sum(octet_length(body)),0) FROM character_media_assets WHERE character_id=$1 AND NOT (section=$2 AND slot_index=$3)", id, slot.Section, slot.Position).Scan(&used); err != nil {
			return MediaMutation{}, err
		}
		if used+int64(len(r.Bytes)) > MaxCharacterMediaBytes {
			return MediaMutation{}, ErrInvalid
		}
		digest := sha256.Sum256([]byte(op))
		asset := hex.EncodeToString(digest[:])
		if _, err := tx.ExecContext(ctx, "INSERT INTO character_media_assets(character_id,section,slot_index,asset_id,mime,width,height,body) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(character_id,section,slot_index) DO UPDATE SET asset_id=EXCLUDED.asset_id,mime=EXCLUDED.mime,width=EXCLUDED.width,height=EXCLUDED.height,body=EXCLUDED.body", id, slot.Section, slot.Position, asset, r.MIME, r.Width, r.Height, r.Bytes); err != nil {
			return MediaMutation{}, err
		}
	} else {
		result, err := tx.ExecContext(ctx, "DELETE FROM character_media_assets WHERE character_id=$1 AND section=$2 AND slot_index=$3", id, slot.Section, slot.Position)
		if err != nil {
			return MediaMutation{}, err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return MediaMutation{}, err
		}
		if n != 1 {
			return MediaMutation{}, ErrNotFound
		}
	}
	next := current + 1
	if _, err := tx.ExecContext(ctx, "UPDATE character_media_state SET revision=$2 WHERE character_id=$1", id, next); err != nil {
		return MediaMutation{}, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO character_media_receipts(character_id,operation_id,payload_hash,result_revision) VALUES($1,$2,$3,$4)", id, op, hash[:], next); err != nil {
		return MediaMutation{}, err
	}
	if err := tx.Commit(); err != nil {
		return MediaMutation{}, err
	}
	return MediaMutation{Version: 1, Revision: strconv.FormatInt(next, 10)}, nil
}

func (s *CharacterMediaStore) Put(ctx context.Context, owner, id, op string, revision int64, slot MediaSlot, raw []byte) (MediaMutation, error) {
	return s.mediaChange(ctx, owner, id, op, revision, slot, "put", raw)
}

func (s *CharacterMediaStore) Delete(ctx context.Context, owner, id, op string, revision int64, slot MediaSlot) (MediaMutation, error) {
	return s.mediaChange(ctx, owner, id, op, revision, slot, "delete", nil)
}
