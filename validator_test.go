package validator

import "testing"

func TestValidate(t *testing.T) {
	cases := []struct {
		chain string
		addr  string
		memo  string
		valid bool
	}{
		{"eth", "0x742d35Cc6634C0532925a3b844Bc454e4438f44e", "", true},
		{"btc", "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4", "", true},
		{"trx", "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb", "", true},
		{"eth", "invalid", "", false},
	}
	for _, tc := range cases {
		got := Validate(tc.chain, tc.addr, tc.memo)
		if got.Valid != tc.valid {
			t.Fatalf("Validate(%q, %q) = %v, want %v", tc.chain, tc.addr, got.Valid, tc.valid)
		}
	}
}
