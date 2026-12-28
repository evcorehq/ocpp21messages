# adjustperiodiceventstream

```go
import "github.com/evcorehq/ocpp21messages/adjustperiodiceventstream"
```

Package adjustperiodiceventstream implements the OCPP 2.1
AdjustPeriodicEventStream message (Part 2, Messages, section 1.1):
AdjustPeriodicEventStreamRequest and AdjustPeriodicEventStreamResponse.

The request goes from the CSMS to the Charging Station. It changes how often the
events of a periodic event stream arrive.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/adjustperiodiceventstream#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    idNumber = 1
)

idValue, err := types.NewInteger(idNumber)
if err != nil {
    fmt.Println(err)

    return
}

periodicEventStreamParams, err := types.NewPeriodicEventStreamParamsType(
    types.PeriodicEventStreamParamsTypeFields{
        Interval:   nil,
        Values:     nil,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := adjustperiodiceventstream.NewRequest(
    adjustperiodiceventstream.RequestFields{
        Id:         idValue,
        Params:     periodicEventStreamParams,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("id:", request.Id())
fmt.Println("params:", request.Params())
```

Output:

```text
id: 1
params: PeriodicEventStreamParamsType{}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Id` | `types.Integer` | Id is id, integer, 0 \<= val, 1..1. Spec: "Required." |
| `Params` | `types.PeriodicEventStreamParamsType` | Params is params, [types.PeriodicEventStreamParamsType], 1..1. Spec: "Required. Updated rate of sending data" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericStatusEnumType` | Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required. Status of operation." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/adjustperiodiceventstream#Request) | Request is the OCPP 2.1 AdjustPeriodicEventStreamRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/adjustperiodiceventstream#NewRequest) | NewRequest returns the AdjustPeriodicEventStreamRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/adjustperiodiceventstream#RequestFields) | RequestFields holds the fields of an AdjustPeriodicEventStreamRequest message (section 1.1.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/adjustperiodiceventstream#Response) | Response is the OCPP 2.1 AdjustPeriodicEventStreamResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/adjustperiodiceventstream#NewResponse) | NewResponse returns the AdjustPeriodicEventStreamResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/adjustperiodiceventstream#ResponseFields) | ResponseFields holds the fields of an AdjustPeriodicEventStreamResponse message (section 1.1.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/adjustperiodiceventstream).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericStatusEnumType
[types.PeriodicEventStreamParamsType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#PeriodicEventStreamParamsType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
