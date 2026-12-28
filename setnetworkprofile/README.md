# setnetworkprofile

```go
import "github.com/evcorehq/ocpp21messages/setnetworkprofile"
```

Package setnetworkprofile implements the OCPP 2.1 SetNetworkProfile message
(Part 2, Messages, section 1.79): SetNetworkProfileRequest and
SetNetworkProfileResponse.

The request goes from the CSMS to the Charging Station. It stores a network
connection profile.

SetNetworkProfileRequest (section 1.79.1): "With this message the CSMS gains the
ability to configure the connection data (e.g. CSMS URL, OCPP version, APN, etc)
on a Charging Station."

SetNetworkProfileResponse (section 1.79.2): "This contains the field definition
of the SetNetworkProfileResponse PDU sent by the Charging Station to the CSMS in
response to a SetNetworkProfileRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setnetworkprofile#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    configurationSlotNumber = 1
    messageTimeoutNumber    = 1
    securityProfileNumber   = 1
)

configurationSlot, err := types.NewInteger(configurationSlotNumber)
if err != nil {
    fmt.Println(err)

    return
}

messageTimeout, err := types.NewInteger(messageTimeoutNumber)
if err != nil {
    fmt.Println(err)

    return
}

ocppCsmsUrl, err := types.NewString2000("example")
if err != nil {
    fmt.Println(err)

    return
}

securityProfile, err := types.NewInteger(securityProfileNumber)
if err != nil {
    fmt.Println(err)

    return
}

networkConnectionProfile, err := types.NewNetworkConnectionProfileType(
    types.NetworkConnectionProfileTypeFields{
        OcppVersion:       nil,
        OcppInterface:     types.OCPPInterfaceEnumTypeWired0,
        OcppTransport:     types.OCPPTransportEnumTypeJSON,
        MessageTimeout:    messageTimeout,
        OcppCsmsUrl:       ocppCsmsUrl,
        SecurityProfile:   securityProfile,
        Identity:          nil,
        BasicAuthPassword: nil,
        Vpn:               nil,
        Apn:               nil,
        CustomData:        nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := setnetworkprofile.NewRequest(
    setnetworkprofile.RequestFields{
        ConfigurationSlot: configurationSlot,
        ConnectionData:    networkConnectionProfile,
        CustomData:        nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("configurationSlot:", request.ConfigurationSlot())
fmt.Println("connectionData:", request.ConnectionData())
```

Output:

```text
configurationSlot: 1
connectionData: NetworkConnectionProfileType{ocppInterface: Wired0, ocppTransport: JSON, messageTimeout: 1, ocppCsmsUrl: example, securityProfile: 1}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConfigurationSlot` | `types.Integer` | ConfigurationSlot is configurationSlot, integer, 1..1. Spec: "Required. Slot in which the configuration should be stored." |
| `ConnectionData` | `types.NetworkConnectionProfileType` | ConnectionData is connectionData, [types.NetworkConnectionProfileType], 1..1. Spec: "Required. Connection details." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.SetNetworkProfileStatusEnumType` | Status is status, [types.SetNetworkProfileStatusEnumType], 1..1. Spec: "Required. Result of operation." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setnetworkprofile#Request) | Request is the OCPP 2.1 SetNetworkProfileRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setnetworkprofile#NewRequest) | NewRequest returns the SetNetworkProfileRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setnetworkprofile#RequestFields) | RequestFields holds the fields of a SetNetworkProfileRequest message (section 1.79.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setnetworkprofile#Response) | Response is the OCPP 2.1 SetNetworkProfileResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setnetworkprofile#NewResponse) | NewResponse returns the SetNetworkProfileResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setnetworkprofile#ResponseFields) | ResponseFields holds the fields of a SetNetworkProfileResponse message (section 1.79.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setnetworkprofile).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.NetworkConnectionProfileType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#NetworkConnectionProfileType
[types.SetNetworkProfileStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#SetNetworkProfileStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
