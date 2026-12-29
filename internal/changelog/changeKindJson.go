package changelog

import (
	"encoding/json"
	"fmt"

	"github.com/denisa/clq/internal/semver"
)

type ChangeKindDto struct {
	Name      string `json:"name"`
	Increment string `json:"increment"`
	Emoji     string `json:"emoji,omitempty"`
}
type ChangeKindsDto []*ChangeKindDto

func (ck *ChangeKind) MarshalJSON() ([]byte, error) {
	var result ChangeKindsDto
	for _, k := range ck.orderedKeys() {
		l := ck.changes[k]
		result = append(result, &ChangeKindDto{Name: k, Increment: l.semver.String(), Emoji: l.emoji})
	}
	return json.Marshal(result)
}

func (ck *ChangeKind) UnmarshalJSON(data []byte) error {
	var dto ChangeKindsDto
	if err := json.Unmarshal(data, &dto); err != nil {
		return err
	}
	for _, val := range dto {
		if val == nil {
			return fmt.Errorf("invalid null change kind")
		}
		inc, err := semver.NewIdentifier(val.Increment)
		if err != nil {
			return fmt.Errorf("error parsing  %q: %q", val.Name, err)
		}
		if err := ck.add(val.Name, inc, val.Emoji); err != nil {
			return err
		}
	}
	return nil
}
