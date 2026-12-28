# notifywebpaymentstarted

```go
import "github.com/evcorehq/ocpp21messages/notifywebpaymentstarted"
```

Package notifywebpaymentstarted implements the OCPP 2.1 NotifyWebPaymentStarted
message (Part 2, Messages, section 1.58): NotifyWebPaymentStartedRequest and
NotifyWebPaymentStartedResponse.

The request goes from the CSMS to the Charging Station. It tells the station
that a driver started a web payment for an EVSE.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifywebpaymentstarted#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    evseIdNumber  = 1
    timeoutNumber = 1
)

evseId, err := types.NewInteger(evseIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

timeout, err := types.NewInteger(timeoutNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := notifywebpaymentstarted.NewRequest(
    notifywebpaymentstarted.RequestFields{
        EvseId:     evseId,
        Timeout:    timeout,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("evseId:", request.EvseId())
fmt.Println("timeout:", request.Timeout())
```

Output:

```text
evseId: 1
timeout: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 0 \<= val, 1..1. Spec: "Required. EVSE id for which transaction is requested." |
| `Timeout` | `types.Integer` | Timeout is timeout, integer, 1..1. Spec: "Required. Timeout value in seconds after which no result of web payment process (e.g. QR code scanning) is to be expected anymore." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifywebpaymentstarted#Request) | Request is the OCPP 2.1 NotifyWebPaymentStartedRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifywebpaymentstarted#NewRequest) | NewRequest returns the NotifyWebPaymentStartedRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifywebpaymentstarted#RequestFields) | RequestFields holds the fields of a NotifyWebPaymentStartedRequest message (section 1.58.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifywebpaymentstarted#Response) | Response is the OCPP 2.1 NotifyWebPaymentStartedResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifywebpaymentstarted#NewResponse) | NewResponse returns the NotifyWebPaymentStartedResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifywebpaymentstarted#ResponseFields) | ResponseFields holds the fields of a NotifyWebPaymentStartedResponse message (section 1.58.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifywebpaymentstarted).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
