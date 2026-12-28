# updatefirmware

```go
import "github.com/evcorehq/ocpp21messages/updatefirmware"
```

Package updatefirmware implements the OCPP 2.1 UpdateFirmware message (Part 2,
Messages, section 1.89): UpdateFirmwareRequest and UpdateFirmwareResponse.

The request goes from the CSMS to the Charging Station. It asks the station to
download and install firmware.

UpdateFirmwareRequest (section 1.89.1): "This contains the field definition of
the UpdateFirmwareRequest PDU sent by the CSMS to the Charging Station."

UpdateFirmwareResponse (section 1.89.2): "This contains the field definition of
the UpdateFirmwareResponse PDU sent by the Charging Station to the CSMS in
response to an UpdateFirmwareRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatefirmware#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    requestIdNumber = 1
)

requestId, err := types.NewInteger(requestIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

location, err := types.NewString2000("example")
if err != nil {
    fmt.Println(err)

    return
}

retrieveDateTime, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

firmware := types.NewFirmwareType(types.FirmwareTypeFields{
    Location:           location,
    RetrieveDateTime:   retrieveDateTime,
    InstallDateTime:    nil,
    SigningCertificate: nil,
    Signature:          nil,
    CustomData:         nil,
})

request, err := updatefirmware.NewRequest(updatefirmware.RequestFields{
    Retries:       nil,
    RetryInterval: nil,
    RequestId:     requestId,
    Firmware:      firmware,
    CustomData:    nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("requestId:", request.RequestId())
fmt.Println("firmware:", request.Firmware())
```

Output:

```text
requestId: 1
firmware: FirmwareType{location: example, retrieveDateTime: 2026-01-02T03:04:05Z}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Retries` | `*types.Integer` | Retries is retries, integer, 0 \<= val, 0..1. Spec: "Optional. This specifies how many times Charging Station must retry to download the firmware before giving up. If this field is not present, it is left to Charging Station to decide how many times it wants to retry. If the value is 0, it means: no retries." |
| `RetryInterval` | `*types.Integer` | RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The interval in seconds after which a retry may be attempted. If this field is not present, it is left to Charging Station to decide how long to wait between attempts." |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this request" |
| `Firmware` | `types.FirmwareType` | Firmware is firmware, [types.FirmwareType], 1..1. Spec: "Required. Specifies the firmware to be updated on the Charging Station." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.UpdateFirmwareStatusEnumType` | Status is status, [types.UpdateFirmwareStatusEnumType], 1..1. Spec: "Required. This field indicates whether the Charging Station was able to accept the request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatefirmware#Request) | Request is the OCPP 2.1 UpdateFirmwareRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatefirmware#NewRequest) | NewRequest returns the UpdateFirmwareRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatefirmware#RequestFields) | RequestFields holds the fields of an UpdateFirmwareRequest message (section 1.89.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatefirmware#Response) | Response is the OCPP 2.1 UpdateFirmwareResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatefirmware#NewResponse) | NewResponse returns the UpdateFirmwareResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatefirmware#ResponseFields) | ResponseFields holds the fields of an UpdateFirmwareResponse message (section 1.89.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatefirmware).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.FirmwareType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#FirmwareType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
[types.UpdateFirmwareStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#UpdateFirmwareStatusEnumType
