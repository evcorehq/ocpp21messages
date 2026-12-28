# clearcache

```go
import "github.com/evcorehq/ocpp21messages/clearcache"
```

Package clearcache implements the OCPP 2.1 ClearCache message (Part 2, Messages,
section 1.10): ClearCacheRequest and ClearCacheResponse.

The request goes from the CSMS to the Charging Station. It empties the
Authorization Cache.

ClearCacheRequest (section 1.10.1): "This contains the field definition of the
ClearCacheRequest PDU sent by the CSMS to the Charging Station. No fields are
defined."

ClearCacheResponse (section 1.10.2): "This contains the field definition of the
ClearCacheResponse PDU sent by the Charging Station to the CSMS in response to a
ClearCacheRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearcache#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request := clearcache.NewRequest(clearcache.RequestFields{
    CustomData: nil,
})

fmt.Println("customData:", request.CustomData())
```

Output:

```text
customData: <nil>
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.ClearCacheStatusEnumType` | Status is status, [types.ClearCacheStatusEnumType], 1..1. Spec: "Required. Accepted if the Charging Station has executed the request, otherwise rejected." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearcache#Request) | Request is the OCPP 2.1 ClearCacheRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearcache#NewRequest) | NewRequest returns the ClearCacheRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearcache#RequestFields) | RequestFields holds the fields of a ClearCacheRequest message (section 1.10.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearcache#Response) | Response is the OCPP 2.1 ClearCacheResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearcache#NewResponse) | NewResponse returns the ClearCacheResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearcache#ResponseFields) | ResponseFields holds the fields of a ClearCacheResponse message (section 1.10.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearcache).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ClearCacheStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ClearCacheStatusEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
