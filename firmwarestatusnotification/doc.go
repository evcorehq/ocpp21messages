// Package firmwarestatusnotification implements the OCPP 2.1
// FirmwareStatusNotification message (Part 2, Messages, section 1.22):
// FirmwareStatusNotificationRequest and FirmwareStatusNotificationResponse.
//
// The request goes from the Charging Station to the CSMS. It reports the
// progress of a firmware update.
//
// FirmwareStatusNotificationRequest (section 1.22.1): "This contains the field
// definition of the FirmwareStatusNotificationRequest PDU sent by the Charging
// Station to the CSMS."
//
// FirmwareStatusNotificationResponse (section 1.22.2): "This contains the field
// definition of the FirmwareStatusNotificationResponse PDU sent by the CSMS to
// the Charging Station in response to a FirmwareStatusNotificationRequest. No
// fields are defined."
//
// The spec says two different things about requestId. L01.FR.20 makes it
// mandatory for every status except Idle. The field also may be absent when
// "the message was triggered by a TriggerMessageRequest AND there is no
// firmware update ongoing", and such a message can have another status, the
// last one that was sent (L01.FR.26). A message value does not hold why the
// Charging Station sent it, so this package accepts a missing requestId with
// every status.
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package firmwarestatusnotification
