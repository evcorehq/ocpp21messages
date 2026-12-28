# setvariables

```go
import "github.com/evcorehq/ocpp21messages/setvariables"
```

Package setvariables implements the OCPP 2.1 SetVariables message (Part 2,
Messages, section 1.81): SetVariablesRequest and SetVariablesResponse.

The request goes from the CSMS to the Charging Station. It writes variables of
the device model.

SetVariablesRequest (section 1.81.1): "This contains the field definition of the
SetVariablesRequest PDU sent by the CSMS to the Charging Station."

SetVariablesResponse (section 1.81.2): "This contains the field definition of
the SetVariablesResponse PDU sent by the Charging Station to the CSMS in
response to a SetVariablesRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariables#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
attributeValue, err := types.NewString2500("example")
if err != nil {
    fmt.Println(err)

    return
}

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

setVariableData, err := types.NewSetVariableDataType(
    types.SetVariableDataTypeFields{
        AttributeType:  nil,
        AttributeValue: attributeValue,
        Component:      component,
        Variable:       variable,
        CustomData:     nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := setvariables.NewRequest(setvariables.RequestFields{
    SetVariableData: []types.SetVariableDataType{setVariableData},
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
| `SetVariableData` | `[]types.SetVariableDataType` | SetVariableData is setVariableData, [types.SetVariableDataType], 1..\*. Spec: "Required. List of Component-Variable pairs and attribute values to set." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `SetVariableResult` | `[]types.SetVariableResultType` | SetVariableResult is setVariableResult, [types.SetVariableResultType], 1..\*. Spec: "Required. List of result statuses per Component-Variable." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariables#Request) | Request is the OCPP 2.1 SetVariablesRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariables#NewRequest) | NewRequest returns the SetVariablesRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariables#RequestFields) | RequestFields holds the fields of a SetVariablesRequest message (section 1.81.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariables#Response) | Response is the OCPP 2.1 SetVariablesResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariables#NewResponse) | NewResponse returns the SetVariablesResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariables#ResponseFields) | ResponseFields holds the fields of a SetVariablesResponse message (section 1.81.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariables).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.SetVariableDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#SetVariableDataType
[types.SetVariableResultType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#SetVariableResultType
