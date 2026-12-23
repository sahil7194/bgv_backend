package controllers

import "testing"

// Every client-safe field must be a real column (or relation) of its table, so
// a renamed column cannot silently drop out of the client portal.
func TestClientVerificationFieldsExist(t *testing.T) {
	for table, keys := range clientVerificationFields {
		have := map[string]bool{}
		for _, f := range verificationFields[table] {
			have[f.col] = true
			if f.kind == fRef {
				have[f.refName()] = true
			}
		}
		for _, k := range keys {
			if !have[k] {
				t.Errorf("%s: %s is not a field", table, k)
			}
		}
	}
}

func TestMaskDocNumber(t *testing.T) {
	for in, want := range map[string]string{"123456789012": "9012", "AB1": "AB1", "ABCDE1234F": "234F"} {
		if got := maskDocNumber(in); got != want {
			t.Errorf("maskDocNumber(%q) = %v, want %q", in, got, want)
		}
	}
}

func TestLotCountsOnly(t *testing.T) {
	got := lotCountsOnly([]byte(`{"verifications":{"pcc_verification":{"count":2,"price":500,"min":1}},"other":1}`))
	if len(got.Verifications) != 1 || got.Verifications["pcc_verification"].Count != 2 {
		t.Fatalf("got %+v", got)
	}
}
