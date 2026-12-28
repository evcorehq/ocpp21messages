# bootnotification

```go
import "github.com/evcorehq/ocpp21messages/bootnotification"
```

Package bootnotification implements the OCPP 2.1 BootNotification message (Part
2, Messages, section 1.5): BootNotificationRequest and BootNotificationResponse.

The request goes from the Charging Station to the CSMS. It announces the station
after a start, and asks to be accepted.

BootNotificationRequest (section 1.5.1): "This contains the field definition of
the BootNotificationRequest PDU sent by the Charging Station to the CSMS."

BootNotificationResponse (section 1.5.2): "This contains the field definition of
the BootNotificationResponse PDU sent by the CSMS to the Charging Station in
response to a BootNotificationRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/bootnotification#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
model, err := types.NewString20("SingleSocketCharger")
if err != nil {
    fmt.Println(err)

    return
}

vendorName, err := types.NewString50("VendorX")
if err != nil {
    fmt.Println(err)

    return
}

chargingStation := types.NewChargingStationType(
    types.ChargingStationTypeFields{
        SerialNumber:    nil,
        Model:           model,
        VendorName:      vendorName,
        FirmwareVersion: nil,
        Modem:           nil,
        CustomData:      nil,
    },
)

request, err := bootnotification.NewRequest(bootnotification.RequestFields{
    Reason:          types.BootReasonEnumTypeApplicationReset,
    ChargingStation: chargingStation,
    CustomData:      nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("reason:", request.Reason())
fmt.Println("chargingStation:", request.ChargingStation())
```

Output:

```text
reason: ApplicationReset
chargingStation: ChargingStationType{model: SingleSocketCharger, vendorName: VendorX}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Reason` | `types.BootReasonEnumType` | Reason is reason, [types.BootReasonEnumType], 1..1. Spec: "Required. This contains the reason for sending this message to the CSMS." |
| `ChargingStation` | `types.ChargingStationType` | ChargingStation is chargingStation, [types.ChargingStationType], 1..1. Spec: "Required. Identifies the Charging Station" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CurrentTime` | `types.DateTime` | CurrentTime is currentTime, dateTime, 1..1. Spec: "Required. This contains the CSMS’s current time." |
| `Interval` | `types.Integer` | Interval is interval, integer, 1..1. Spec: "Required. When Status is Accepted, this contains the heartbeat interval in seconds. If the CSMS returns something other than Accepted, the value of the interval field indicates the minimum wait time before sending a next BootNotification request." |
| `Status` | `types.RegistrationStatusEnumType` | Status is status, [types.RegistrationStatusEnumType], 1..1. Spec: "Required. This contains whether the Charging Station has been registered within the CSMS." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/bootnotification#Request) | Request is the OCPP 2.1 BootNotificationRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/bootnotification#NewRequest) | NewRequest returns the BootNotificationRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/bootnotification#RequestFields) | RequestFields holds the fields of a BootNotificationRequest message (section 1.5.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/bootnotification#Response) | Response is the OCPP 2.1 BootNotificationResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/bootnotification#NewResponse) | NewResponse returns the BootNotificationResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/bootnotification#ResponseFields) | ResponseFields holds the fields of a BootNotificationResponse message (section 1.5.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/bootnotification).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.BootReasonEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#BootReasonEnumType
[types.ChargingStationType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingStationType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.RegistrationStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#RegistrationStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
