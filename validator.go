package validator

import (
	"regexp"
	"strings"
)

// Result describes address format validity and memo requirements for a chain.
type Result struct {
	Chain        string
	Valid        bool
	RequiresMemo bool
	Reason       string
}

var (
	evmRe     = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)
	btcLegacy = regexp.MustCompile(`^[13][a-km-zA-HJ-NP-Z1-9]{25,34}$`)
	btcBech32 = regexp.MustCompile(`^bc1[qpzry9x8gf2tvdw0s3jn54khce6mua7l]{25,87}$`)
	solRe     = regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{32,44}$`)
	trxRe     = regexp.MustCompile(`^T[1-9A-HJ-NP-Za-km-z]{33}$`)
	xrpRe     = regexp.MustCompile(`^r[1-9A-HJ-NP-Za-km-z]{24,34}$`)
	xlmRe     = regexp.MustCompile(`^G[A-Z2-7]{55}$`)
	tonRe     = regexp.MustCompile(`^(EQ|UQ)[A-Za-z0-9_-]{46}$`)
)

// Validate checks address syntax and optional memo/tag presence for supported chains.
func Validate(chain, address, memo string) Result {
	c := strings.ToLower(strings.TrimSpace(chain))
	a := strings.TrimSpace(address)
	m := strings.TrimSpace(memo)

	switch c {
	case "eth", "ethereum", "bsc", "polygon", "arbitrum", "optimism", "base", "avax":
		if evmRe.MatchString(a) {
			return Result{Chain: c, Valid: true}
		}
		return Result{Chain: c, Valid: false, Reason: "expected 0x + 40 hex chars"}
	case "btc", "bitcoin":
		if btcLegacy.MatchString(a) || btcBech32.MatchString(strings.ToLower(a)) {
			return Result{Chain: c, Valid: true}
		}
		return Result{Chain: c, Valid: false, Reason: "expected Bitcoin Base58 or bc1 Bech32 address"}
	case "sol", "solana":
		if solRe.MatchString(a) {
			return Result{Chain: c, Valid: true}
		}
		return Result{Chain: c, Valid: false, Reason: "expected Solana Base58 address"}
	case "trx", "tron":
		if trxRe.MatchString(a) {
			return Result{Chain: c, Valid: true}
		}
		return Result{Chain: c, Valid: false, Reason: "expected Tron T-address (34 chars)"}
	case "xrp", "ripple":
		if !xrpRe.MatchString(a) {
			return Result{Chain: c, Valid: false, RequiresMemo: true, Reason: "expected XRP r-address"}
		}
		return Result{Chain: c, Valid: true, RequiresMemo: true, Reason: memoNote(m, "destination tag recommended for exchange deposits")}
	case "xlm", "stellar":
		if !xlmRe.MatchString(a) {
			return Result{Chain: c, Valid: false, RequiresMemo: true, Reason: "expected Stellar G-address (56 chars)"}
		}
		return Result{Chain: c, Valid: true, RequiresMemo: true, Reason: memoNote(m, "memo required for exchange/custodial deposits")}
	case "ton":
		if !tonRe.MatchString(a) {
			return Result{Chain: c, Valid: false, RequiresMemo: true, Reason: "expected TON EQ/UQ address (48 chars)"}
		}
		return Result{Chain: c, Valid: true, RequiresMemo: true, Reason: memoNote(m, "memo/comment may be required by exchanges")}
	default:
		return Result{Chain: c, Valid: false, Reason: "unsupported chain"}
	}
}

func memoNote(memo, hint string) string {
	if memo == "" {
		return hint
	}
	return ""
}
