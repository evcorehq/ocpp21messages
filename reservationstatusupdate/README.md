# reservationstatusupdate

```go
import "github.com/evcorehq/ocpp21messages/reservationstatusupdate"
```

Package reservationstatusupdate implements the OCPP 2.1 ReservationStatusUpdate
message (Part 2, Messages, section 1.68): ReservationStatusUpdateRequest and
ReservationStatusUpdateResponse.

The request goes from the Charging Station to the CSMS. It reports that a
reservation expired or was removed.

ReservationStatusUpdateRequest (section 1.68.1): "This contains the field
definition of the ReservationStatusUpdateRequest PDU sent by the Charging
Station to the CSMS."

ReservationStatusUpdateResponse (section 1.68.2): "This contains the field
definition of the ReservationStatusUpdateResponse PDU sent by the CSMS to the
Charging Station in response to a ReservationStatusUpdateRequest. No fields are
defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservationstatusupdate#hdr-Messages)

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

reservationUpdateStatus := types.ReservationUpdateStatusEnumTypeExpired

request, err := reservationstatusupdate.NewRequest(
    reservationstatusupdate.RequestFields{
        ReservationId:           reservationId,
        ReservationUpdateStatus: reservationUpdateStatus,
        CustomData:              nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("reservationId:", request.ReservationId())
fmt.Println("reservationUpdateStatus:", request.ReservationUpdateStatus())
```

Output:

```text
reservationId: 1
reservationUpdateStatus: Expired
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ReservationId` | `types.Integer` | ReservationId is reservationId, integer, 0 \<= val, 1..1. Spec: "Required. The ID of the reservation." |
| `ReservationUpdateStatus` | `types.ReservationUpdateStatusEnumType` | ReservationUpdateStatus is reservationUpdateStatus, [types.ReservationUpdateStatusEnumType], 1..1. Spec: "Required. The updated reservation status." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservationstatusupdate#Request) | Request is the OCPP 2.1 ReservationStatusUpdateRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservationstatusupdate#NewRequest) | NewRequest returns the ReservationStatusUpdateRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservationstatusupdate#RequestFields) | RequestFields holds the fields of a ReservationStatusUpdateRequest message (section 1.68.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservationstatusupdate#Response) | Response is the OCPP 2.1 ReservationStatusUpdateResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservationstatusupdate#NewResponse) | NewResponse returns the ReservationStatusUpdateResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservationstatusupdate#ResponseFields) | ResponseFields holds the fields of a ReservationStatusUpdateResponse message (section 1.68.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservationstatusupdate).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.ReservationUpdateStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ReservationUpdateStatusEnumType
