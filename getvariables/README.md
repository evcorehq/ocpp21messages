# getvariables

```go
import "github.com/evcorehq/ocpp21messages/getvariables"
```

Package getvariables implements the OCPP 2.1 GetVariables message (Part 2,
Messages, section 1.39): GetVariablesRequest and GetVariablesResponse.

The request goes from the CSMS to the Charging Station. It reads variables of
the device model.

GetVariablesRequest (section 1.39.1): "This contains the field definition of the
GetVariablesRequest PDU sent by the CSMS to the Charging Station."

GetVariablesResponse (section 1.39.2): "This contains the field definition of
the GetVariablesResponse PDU sent by the CSMS to the Charging Station in
response to GetVariablesRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getvariables#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
name, err := types.NewIdentifierString50("example")
if err != nil {
    fmt.Println(err)

    return
}

component, err := types.NewComponentType(types.ComponentTypeFields{
    Name:       name,
    Instance:   nil,
    Evse:       nil,
    CustomData: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

name2, err := types.NewIdentifierString50("example")
if err != nil {
    fmt.Println(err)

    return
}

variable := types.NewVariableType(types.VariableTypeFields{
    Name:       name2,
    Instance:   nil,
    CustomData: nil,
})

getVariableData, err := types.NewGetVariableDataType(
    types.GetVariableDataTypeFields{
        AttributeType: nil,
        Component:     component,
        Variable:      variable,
        CustomData:    nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := getvariables.NewRequest(getvariables.RequestFields{
    GetVariableData: []types.GetVariableDataType{getVariableData},
    CustomData:      nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("customData:", request.CustomData())
```

Output:

```text
customData: <nil>
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `GetVariableData` | `[]types.GetVariableDataType` | GetVariableData is getVariableData, [types.GetVariableDataType], 1..\*. Spec: "Required. List of requested variables." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `GetVariableResult` | `[]types.GetVariableResultType` | GetVariableResult is getVariableResult, [types.GetVariableResultType], 1..\*. Spec: "Required. List of requested variables and their values." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getvariables#Request) | Request is the OCPP 2.1 GetVariablesRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getvariables#NewRequest) | NewRequest returns the GetVariablesRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getvariables#RequestFields) | RequestFields holds the fields of a GetVariablesRequest message (section 1.39.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getvariables#Response) | Response is the OCPP 2.1 GetVariablesResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getvariables#NewResponse) | NewResponse returns the GetVariablesResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getvariables#ResponseFields) | ResponseFields holds the fields of a GetVariablesResponse message (section 1.39.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getvariables).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GetVariableDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GetVariableDataType
[types.GetVariableResultType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GetVariableResultType
