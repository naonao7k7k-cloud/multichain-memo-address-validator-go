# multichain-memo-address-validator-go

Zero-dependency Go library for validating cryptocurrency receiving/refund addresses and checking memo/destination-tag requirements before broadcasting cross-chain transfers.

Built as a lightweight open-source companion to [VeerSwap](https://veerswap.com/) (a non-custodial deposit-address swap service supporting 70+ chains and 300+ assets with no wallet connection, no sign-up, and no token approvals). For practical guidance on preventing wrong-network and missing-memo errors, see the [VeerSwap Wrong-Network & Memo Guide](https://veerswap.com/guides/wrong-network).

## Supported Chains

- **EVM** (`eth`, `bsc`, `polygon`, `arbitrum`, `optimism`, `base`, `avax`)
- **Bitcoin** (`btc` — P2PKH, P2SH, Bech32/Bech32m)
- **Solana** (`sol` — Base58 32–44 chars)
- **Tron** (`trx` — Base58 `T...` 34 chars)
- **XRP Ledger** (`xrp` — Classic `r...` + optional destination tag)
- **Stellar** (`xlm` — `G...` Ed25519 public key + memo guidance)
- **TON** (`ton` — `EQ`/`UQ` Base64url 48 chars + memo/comment guidance)

## Usage

```go
package main

import (
    "fmt"
    validator "github.com/naonao7k7k-cloud/multichain-memo-address-validator-go"
)

func main() {
    res := validator.Validate("eth", "0x742d35Cc6634C0532925a3b844Bc454e4438f44e", "")
    fmt.Printf("valid=%v requiresMemo=%v\n", res.Valid, res.RequiresMemo)
}
```
