// Package notifyperiodiceventstream implements the OCPP 2.1
// NotifyPeriodicEventStream message (Part 2, Messages, section 1.54). It is a
// message of messageType SEND: it has no response, so the package has a Request
// and no Response.
//
// The message goes from the Charging Station to the CSMS. It sends the values
// of a periodic event stream, and gets no response.
//
// # Messages
//
// Build the message with [NewRequest] and [RequestFields]. Each message is an
// immutable value: its fields are unexported, and each field has an accessor
// with the spec name. An optional field is a pointer, and nil means that the
// message does not have the field. The constructors copy pointers and slices,
// and the accessors return copies.
package notifyperiodiceventstream
