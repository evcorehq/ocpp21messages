# setmonitoringbase

```go
import "github.com/evcorehq/ocpp21messages/setmonitoringbase"
```

Package setmonitoringbase implements the OCPP 2.1 SetMonitoringBase message
(Part 2, Messages, section 1.77): SetMonitoringBaseRequest and
SetMonitoringBaseResponse.

The request goes from the CSMS to the Charging Station. It activates a
predefined set of monitors.

SetMonitoringBaseRequest (section 1.77.1): "This contains the field definition
of the SetMonitoringBaseRequest PDU sent by the CSMS to the Charging Station."

SetMonitoringBaseResponse (section 1.77.2): "This contains the field definition
of the SetMonitoringBaseResponse PDU sent by the Charging Station to the CSMS in
response to a SetMonitoringBaseRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringbase#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request, err := setmonitoringbase.NewRequest(
    setmonitoringbase.RequestFields{
        MonitoringBase: types.MonitoringBaseEnumTypeAll,
        CustomData:     nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("monitoringBase:", request.MonitoringBase())
```

Output:

```text
monitoringBase: All
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `MonitoringBase` | `types.MonitoringBaseEnumType` | MonitoringBase is monitoringBase, [types.MonitoringBaseEnumType], 1..1. Spec: "Required. Specify which monitoring base will be set" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericDeviceModelStatusEnumType` | Status is status, [types.GenericDeviceModelStatusEnumType], 1..1. Spec: "Required. Indicates whether the Charging Station was able to accept the request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringbase#Request) | Request is the OCPP 2.1 SetMonitoringBaseRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringbase#NewRequest) | NewRequest returns the SetMonitoringBaseRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringbase#RequestFields) | RequestFields holds the fields of a SetMonitoringBaseRequest message (section 1.77.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringbase#Response) | Response is the OCPP 2.1 SetMonitoringBaseResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringbase#NewResponse) | NewResponse returns the SetMonitoringBaseResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringbase#ResponseFields) | ResponseFields holds the fields of a SetMonitoringBaseResponse message (section 1.77.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringbase).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericDeviceModelStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericDeviceModelStatusEnumType
[types.MonitoringBaseEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#MonitoringBaseEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
