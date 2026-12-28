# transactionevent

```go
import "github.com/evcorehq/ocpp21messages/transactionevent"
```

Package transactionevent implements the OCPP 2.1 TransactionEvent message (Part
2, Messages, section 1.84): TransactionEventRequest and
TransactionEventResponse.

The request goes from the Charging Station to the CSMS. It reports the start, an
update or the end of a transaction.

TransactionEventRequest (section 1.84.1): "This section contains the field
definition of the TransactionEventRequest PDU sent by the Charging Station to
the CSMS. For each of the eventTypes; Started, Updated and Ended, the
corresponding cardinality is specified."

TransactionEventResponse (section 1.84.2): "This contains the field definition
of the TransactionEventResponse PDU sent by the CSMS to the Charging Station in
response to a TransactionEventRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/transactionevent#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    seqNoNumber = 1
)

timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

triggerReason := types.TriggerReasonEnumTypeAbnormalCondition

seqNo, err := types.NewInteger(seqNoNumber)
if err != nil {
    fmt.Println(err)

    return
}

transactionId, err := types.NewIdentifierString36("example")
if err != nil {
    fmt.Println(err)

    return
}

transaction, err := types.NewTransactionType(types.TransactionTypeFields{
    TransactionId:     transactionId,
    ChargingState:     nil,
    TimeSpentCharging: nil,
    StoppedReason:     nil,
    RemoteStartId:     nil,
    OperationMode:     nil,
    TariffId:          nil,
    TransactionLimit:  nil,
    CustomData:        nil,
})
if err != nil {
    fmt.Println(err)

    return
}

request, err := transactionevent.NewRequest(transactionevent.RequestFields{
    EventType:             types.TransactionEventEnumTypeEnded,
    Timestamp:             timestamp,
    TriggerReason:         triggerReason,
    SeqNo:                 seqNo,
    Offline:               nil,
    NumberOfPhasesUsed:    nil,
    CableMaxCurrent:       nil,
    ReservationId:         nil,
    PreconditioningStatus: nil,
    EvseSleep:             nil,
    MeterValue:            nil,
    IdToken:               nil,
    Evse:                  nil,
    TransactionInfo:       transaction,
    CostDetails:           nil,
    CustomData:            nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("eventType:", request.EventType())
fmt.Println("timestamp:", request.Timestamp())
fmt.Println("triggerReason:", request.TriggerReason())
fmt.Println("seqNo:", request.SeqNo())
```

Output:

```text
eventType: Ended
timestamp: 2026-01-02T03:04:05Z
triggerReason: AbnormalCondition
seqNo: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `EventType` | `types.TransactionEventEnumType` | EventType is eventType, [types.TransactionEventEnumType], 1..1. Spec: "Required. This contains the type of this event. The first TransactionEvent of a transaction SHALL contain: 'Started' The last TransactionEvent of a transaction SHALL contain: 'Ended' All others SHALL contain: 'Updated'" |
| `Timestamp` | `types.DateTime` | Timestamp is timestamp, dateTime, 1..1. Spec: "Required. The date and time at which this transaction event occurred." |
| `TriggerReason` | `types.TriggerReasonEnumType` | TriggerReason is triggerReason, [types.TriggerReasonEnumType], 1..1. Spec: "Required. Reason the Charging Station sends this message to the CSMS" |
| `SeqNo` | `types.Integer` | SeqNo is seqNo, integer, 0 \<= val, 1..1. Spec: "Required. Incremental sequence number, helps with determining if all messages of a transaction have been received." |
| `Offline` | `*bool` | Offline is offline, boolean, 0..1. Spec: "Optional. Indication that this transaction event happened when the Charging Station was offline. Default = false, meaning: the event occurred when the Charging Station was online." |
| `NumberOfPhasesUsed` | `*types.Integer` | NumberOfPhasesUsed is numberOfPhasesUsed, integer, 0 \<= val \<= 3, 0..1. Spec: "Optional. If the Charging Station is able to report the number of phases used, then it SHALL provide it. When omitted the CSMS may be able to determine the number of phases used as follows: 1: The numberPhases in the currently used ChargingSchedule. 2: The number of phases provided via device management." |
| `CableMaxCurrent` | `*types.Integer` | CableMaxCurrent is cableMaxCurrent, integer, 0..1. Spec: "Optional. The maximum current of the connected cable in Ampere (A)." |
| `ReservationId` | `*types.Integer` | ReservationId is reservationId, integer, 0 \<= val, 0..1. Spec: "Optional. This contains the Id of the reservation that terminates as a result of this transaction." |
| `PreconditioningStatus` | `*types.PreconditioningStatusEnumType` | PreconditioningStatus is preconditioningStatus, [types.PreconditioningStatusEnumType], 0..1. Spec: "Optional. (2.1) The current preconditioning status of the BMS in the EV. Default value is Unknown." |
| `EvseSleep` | `*bool` | EvseSleep is evseSleep, boolean, 0..1. Spec: "Optional. (2.1) True when EVSE electronics are in sleep mode for this transaction. Default value (when absent) is false." |
| `MeterValue` | `[]types.MeterValueType` | MeterValue is meterValue, [types.MeterValueType], 0..\*. Spec: "Optional. This contains the meter values relevant to the transaction. Depending on the eventType of this TransactionEventRequest the following Configuration Variable is used to configure which measurands are used: Started: SampledDataTxStartedMeasurands Updated: SampledDataTxUpdatedMeasurands and AlignedDataMeasurands Ended: SampledDataTxEndedMeasurands and AlignedDataTxEndedMeasurands" |
| `IdToken` | `*types.IdTokenType` | IdToken is idToken, [types.IdTokenType], 0..1. Spec: "Optional. This contains the identifier for which a transaction is (or will be) started or stopped. Is required when the EV Driver becomes authorized for this transaction and when the EV Driver ends authorization. The IdToken should only be sent once in a TransactionEventRequest for every authorization (for starting or for stopping) done for this transaction, so that CSMS can return the idTokenInfo in the TransactionEventResponse. idToken should not be present in the TransactionEventRequest when a transaction is ended by a RequestStopTransactionRequest or a ResetRequest." |
| `Evse` | `*types.EVSEType` | Evse is evse, [types.EVSEType], 0..1. Spec: "Optional. This identifies which evse (and connector) of the Charging Station is used." |
| `TransactionInfo` | `types.TransactionType` | TransactionInfo is transactionInfo, [types.TransactionType], 1..1. Spec: "Required. Contains transaction specific information." |
| `CostDetails` | `*types.CostDetailsType` | CostDetails is costDetails, [types.CostDetailsType], 0..1. Spec: "Optional. (2.1) Optional. Only required in TransactionEventRequest('Ended') and only if Charging Station calculated cost locally." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `TotalCost` | `*types.Decimal` | TotalCost is totalCost, decimal, 0..1. Spec: "Optional. When eventType of TransactionEventRequest is Updated, then this value contains the running cost. When eventType of TransactionEventRequest is Ended, then this contains the final total cost of this transaction, including taxes, in the currency configured with the Configuration Variable: Currency. Absence of this value does not imply that the transaction was free. To indicate a free transaction, the CSMS SHALL send a value of 0.00." |
| `ChargingPriority` | `*types.Integer` | ChargingPriority is chargingPriority, integer, 0..1. Spec: "Optional. Priority from a business point of view. Default priority is 0, The range is from -9 to 9. Higher values indicate a higher priority. The chargingPriority in TransactionEventResponse is temporarily, so it may not be set in the IdTokenInfoType afterwards. Also the chargingPriority in TransactionEventResponse has a higher priority than the one in IdTokenInfoType." |
| `IdTokenInfo` | `*types.IdTokenInfoType` | IdTokenInfo is idTokenInfo, [types.IdTokenInfoType], 0..1. Spec: "Optional. This contains information about authorization status, expiry and group id. Is required when the transactionEventRequest contained an idToken." |
| `UpdatedPersonalMessage` | `*types.MessageContentType` | UpdatedPersonalMessage is updatedPersonalMessage, [types.MessageContentType], 0..1. Spec: "Optional. This can contain updated personal message that can be shown to the EV Driver. This can be used to provide updated tariff information ." |
| `UpdatedPersonalMessageExtra` | `[]types.MessageContentType` | UpdatedPersonalMessageExtra is updatedPersonalMessageExtra, [types.MessageContentType], 0..4. Spec: "Optional. (2.1) Additional languages besides the default language in updatedPersonalMessage." |
| `TransactionLimit` | `*types.TransactionLimitType` | TransactionLimit is transactionLimit, [types.TransactionLimitType], 0..1. Spec: "Optional. (2.1) Maximum cost/energy/time limit allowed for this transaction." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/transactionevent#Request) | Request is the OCPP 2.1 TransactionEventRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/transactionevent#NewRequest) | NewRequest returns the TransactionEventRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/transactionevent#RequestFields) | RequestFields holds the fields of a TransactionEventRequest message (section 1.84.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/transactionevent#Response) | Response is the OCPP 2.1 TransactionEventResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/transactionevent#NewResponse) | NewResponse returns the TransactionEventResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/transactionevent#ResponseFields) | ResponseFields holds the fields of a TransactionEventResponse message (section 1.84.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/transactionevent).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CostDetailsType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CostDetailsType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.EVSEType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#EVSEType
[types.IdTokenInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#IdTokenInfoType
[types.IdTokenType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#IdTokenType
[types.MessageContentType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#MessageContentType
[types.MeterValueType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#MeterValueType
[types.PreconditioningStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#PreconditioningStatusEnumType
[types.TransactionEventEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TransactionEventEnumType
[types.TransactionLimitType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TransactionLimitType
[types.TransactionType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TransactionType
[types.TriggerReasonEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TriggerReasonEnumType
