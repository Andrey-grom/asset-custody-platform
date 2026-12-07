// Package ledger is reserved for the custody ledger bounded context:
// wallets, balances, and the transfer lifecycle.
//
// The domain model is not defined yet. When it is, this package must not
// import internal/platform. cmd/custody wires infrastructure in.
package ledger
