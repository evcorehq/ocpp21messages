// Package changetransactiontariff implements the OCPP 2.1
// ChangeTransactionTariff message (Part 2, Messages, section 1.9):
// ChangeTransactionTariffRequest and ChangeTransactionTariffResponse.
//
// The request goes from the CSMS to the Charging Station. It changes the
// tariff of a running transaction.
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package changetransactiontariff
