package payarc

import (
	"bytes"
	"encoding/json"
)

// ExternalOrderID is the order id a merchant attached to a charge. PayArc returns it as a JSON
// string, a number or null, and one value of an unexpected type fails the decode of a whole page.
type ExternalOrderID string

func (id *ExternalOrderID) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(data, []byte(`"`)) {
		return json.Unmarshal(data, (*string)(id))
	}

	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}

	*id = ExternalOrderID(number)

	return nil
}
