# getlog

```go
import "github.com/evcorehq/ocpp21messages/getlog"
```

Package getlog implements the OCPP 2.1 GetLog message (Part 2, Messages, section
1.33): GetLogRequest and GetLogResponse.

The request goes from the CSMS to the Charging Station. It asks the station to
upload a log file.

GetLogRequest (section 1.33.1): "This contains the field definition of the
GetLogRequest PDU sent by the CSMS to the Charging Station."

GetLogResponse (section 1.33.2): "This contains the field definition of the
GetLogResponse PDU sent by the Charging Station to the CSMS in response to a
GetLogRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlog#hdr-Messages)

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

remoteLocation, err := types.NewString2000("example")
if err != nil {
    fmt.Println(err)

    return
}

logParameters := types.NewLogParametersType(types.LogParametersTypeFields{
    RemoteLocation:  remoteLocation,
    OldestTimestamp: nil,
    LatestTimestamp: nil,
    CustomData:      nil,
})

request, err := getlog.NewRequest(getlog.RequestFields{
    LogType:       types.LogEnumTypeDiagnosticsLog,
    RequestId:     requestId,
    Retries:       nil,
    RetryInterval: nil,
    Log:           logParameters,
    CustomData:    nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("logType:", request.LogType())
fmt.Println("requestId:", request.RequestId())
fmt.Println("log:", request.Log())
```

Output:

```text
logType: DiagnosticsLog
requestId: 1
log: LogParametersType{remoteLocation: example}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `LogType` | `types.LogEnumType` | LogType is logType, [types.LogEnumType], 1..1. Spec: "Required. This contains the type of log file that the Charging Station should send." |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this request" |
| `Retries` | `*types.Integer` | Retries is retries, integer, 0 \<= val, 0..1. Spec: "Optional. This specifies how many times the Charging Station must retry to upload the log before giving up. If this field is not present, it is left to Charging Station to decide how many times it wants to retry. If the value is 0, it means: no retries." |
| `RetryInterval` | `*types.Integer` | RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The interval in seconds after which a retry may be attempted. If this field is not present, it is left to Charging Station to decide how long to wait between attempts." |
| `Log` | `types.LogParametersType` | Log is log, [types.LogParametersType], 1..1. Spec: "Required. This field specifies the requested log and the location to which the log should be sent." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.LogStatusEnumType` | Status is status, [types.LogStatusEnumType], 1..1. Spec: "Required. This field indicates whether the Charging Station was able to accept the request." |
| `Filename` | `*types.String255` | Filename is filename, string\[0..255\], 0..1. Spec: "Optional. This contains the name of the log file that will be uploaded. This field is not present when no logging information is available." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlog#Request) | Request is the OCPP 2.1 GetLogRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlog#NewRequest) | NewRequest returns the GetLogRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlog#RequestFields) | RequestFields holds the fields of a GetLogRequest message (section 1.33.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlog#Response) | Response is the OCPP 2.1 GetLogResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlog#NewResponse) | NewResponse returns the GetLogResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlog#ResponseFields) | ResponseFields holds the fields of a GetLogResponse message (section 1.33.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlog).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.LogEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#LogEnumType
[types.LogParametersType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#LogParametersType
[types.LogStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#LogStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
