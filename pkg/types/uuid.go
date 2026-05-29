package types

import (
	"database/sql/driver"
	"encoding/base64"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
)

type UUID struct {
	uuid.UUID
}

var NilUUID UUID

func (v UUID) Value() (driver.Value, error) {
	return v.String(), nil
}
func (v *UUID) Scan(src interface{}) error {
	return v.UUID.Scan(src)
}
func (v *UUID) CompactString() string {
	return hex.EncodeToString(v.UUID[:])
}

func (v *UUID) IsNil() bool {
	return v == nil || *v == NilUUID
}

// ShortUUID returns a shortened version of the UUID. Safe for use in URLs.
func (v UUID) ShortUUID() string {
	return base64.URLEncoding.EncodeToString(v.UUID[:])
}

// ToTimeType returns time of UUID as [time.Time].
// Results valid only for version 1, 2, 6 and 7 UUIDs.
func (v UUID) ToTimeType() time.Time {
	return time.Unix(v.Time().UnixTime())
}

func RandomUUID() UUID {
	u, _ := uuid.NewRandom()
	return UUID{
		UUID: u,
	}
}

func RandomUUIDV7() UUID {
	u, _ := uuid.NewV7()
	return UUID{
		UUID: u,
	}
}

func ParseUUID(s string) UUID {
	u, _ := uuid.Parse(s)
	return UUID{
		UUID: u,
	}
}

// ParseUUIDWithError is the same as ParseUUID but returns error if provided uuid is invalid.
func ParseUUIDWithError(s string) (UUID, error) {
	u, err := uuid.Parse(s)
	return UUID{
		UUID: u,
	}, err
}

func ParseCompactUUID(s string) UUID {
	decoded, _ := hex.DecodeString(s)
	u, _ := uuid.ParseBytes(decoded)
	return UUID{
		UUID: u,
	}
}

func ParseShortUUID(s string) (UUID, error) {
	raw, err := base64.URLEncoding.DecodeString(s)
	if err != nil {
		return NilUUID, err
	}
	id, err := uuid.FromBytes(raw)
	if err != nil {
		return NilUUID, err
	}
	return UUID{UUID: id}, nil
}

func MakeToStringSlice(uuids []UUID) []string {
	result := make([]string, len(uuids))
	for i, u := range uuids {
		result[i] = u.String()
	}
	return result
}
