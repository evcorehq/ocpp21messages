# cancelreservation

```go
import "github.com/evcorehq/ocpp21messages/cancelreservation"
```

Package cancelreservation implements the OCPP 2.1 CancelReservation message
(Part 2, Messages, section 1.6): CancelReservationRequest and
CancelReservationResponse.

The request goes from the CSMS to the Charging Station. It cancels a
reservation.

CancelReservationRequest (section 1.6.1): "This contains the field definition of
the CancelReservationRequest PDU sent by the CSMS to the Charging Station."

CancelReservationResponse (section 1.6.2): "This contains the field definition
of the CancelReservationResponse PDU sent by the Charging Station to the CSMS in
response to a CancelReservationRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cancelreservation#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    reservationIdNumber = 1
)

reservationId, err := types.NewInteger(reservationIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := cancelreservation.NewRequest(
    cancelreservation.RequestFields{
        ReservationId: reservationId,
        CustomData:    nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("reservationId:", request.ReservationId())
```

Output:

```text
reservationId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ReservationId` | `types.Integer` | ReservationId is reservationId, integer, 0 \<= val, 1..1. Spec: "Required. Id of the reservation to cancel." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.CancelReservationStatusEnumType` | Status is status, [types.CancelReservationStatusEnumType], 1..1. Spec: "Required. This indicates the success or failure of the canceling of a reservation by CSMS." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cancelreservation#Request) | Request is the OCPP 2.1 CancelReservationRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cancelreservation#NewRequest) | NewRequest returns the CancelReservationRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cancelreservation#RequestFields) | RequestFields holds the fields of a CancelReservationRequest message (section 1.6.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cancelreservation#Response) | Response is the OCPP 2.1 CancelReservationResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cancelreservation#NewResponse) | NewResponse returns the CancelReservationResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cancelreservation#ResponseFields) | ResponseFields holds the fields of a CancelReservationResponse message (section 1.6.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cancelreservation).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CancelReservationStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CancelReservationStatusEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
