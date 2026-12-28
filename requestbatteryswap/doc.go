// Package requestbatteryswap implements the OCPP 2.1 RequestBatterySwap message
// (Part 2, Messages, section 1.65): RequestBatterySwapRequest and
// RequestBatterySwapResponse.
//
// The request goes from the CSMS to the Charging Station. It starts a battery
// swap for an identifier.
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package requestbatteryswap
