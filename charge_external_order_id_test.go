package payarc

import (
	"encoding/json"
	"testing"
)

func TestChargesResponse_ExternalOrderID(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want ExternalOrderID
	}{
		{"string", `"INV-1042"`, "INV-1042"},
		{"numeric string", `"1042"`, "1042"},
		{"empty string", `""`, ""},
		{"number", `1042`, "1042"},
		{"null", `null`, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var res ChargesResponse
			if err := json.Unmarshal([]byte(`{"data":[{"id":"a","external_order_id":`+tt.raw+`},{"id":"b"}]}`), &res); err != nil {
				t.Fatalf("decode: %v", err)
			}

			if len(res.Charges) != 2 || res.Charges[1].ID != "b" {
				t.Fatalf("charges = %+v, want both", res.Charges)
			}

			if got := res.Charges[0].ExternalOrderID; got != tt.want {
				t.Errorf("ExternalOrderID = %q, want %q", got, tt.want)
			}
		})
	}
}
