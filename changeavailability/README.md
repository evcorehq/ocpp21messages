# changeavailability

```go
import "github.com/evcorehq/ocpp21messages/changeavailability"
```

Package changeavailability implements the OCPP 2.1 ChangeAvailability message
(Part 2, Messages, section 1.8): ChangeAvailabilityRequest and
ChangeAvailabilityResponse.

The request goes from the CSMS to the Charging Station. It takes the station, an
EVSE or a connector in or out of service.

ChangeAvailabilityRequest (section 1.8.1): "This contains the field definition
of the ChangeAvailabilityRequest PDU sent by the CSMS to the Charging Station."

ChangeAvailabilityResponse (section 1.8.2): "This contains the field definition
of the ChangeAvailabilityResponse PDU sent by the Charging Station to the CSMS."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changeavailability#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
operationalStatus := types.OperationalStatusEnumTypeInoperative

request, err := changeavailability.NewRequest(
    changeavailability.RequestFields{
        OperationalStatus: operationalStatus,
        Evse:              nil,
        CustomData:        nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("operationalStatus:", request.OperationalStatus())
```

Output:

```text
operationalStatus: Inoperative
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `OperationalStatus` | `types.OperationalStatusEnumType` | OperationalStatus is operationalStatus, [types.OperationalStatusEnumType], 1..1. Spec: "Required. This contains the type of availability change that the Charging Station should perform." |
| `Evse` | `*types.EVSEType` | Evse is evse, [types.EVSEType], 0..1. Spec: "Optional. Contains Id’s to designate a specific EVSE/connector by index numbers. When omitted, the message refers to the Charging Station as a whole." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.ChangeAvailabilityStatusEnumType` | Status is status, [types.ChangeAvailabilityStatusEnumType], 1..1. Spec: "Required. This indicates whether the Charging Station is able to perform the availability change." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changeavailability#Request) | Request is the OCPP 2.1 ChangeAvailabilityRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changeavailability#NewRequest) | NewRequest returns the ChangeAvailabilityRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changeavailability#RequestFields) | RequestFields holds the fields of a ChangeAvailabilityRequest message (section 1.8.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changeavailability#Response) | Response is the OCPP 2.1 ChangeAvailabilityResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changeavailability#NewResponse) | NewResponse returns the ChangeAvailabilityResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changeavailability#ResponseFields) | ResponseFields holds the fields of a ChangeAvailabilityResponse message (section 1.8.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changeavailability).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChangeAvailabilityStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChangeAvailabilityStatusEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.EVSEType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#EVSEType
[types.OperationalStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#OperationalStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
