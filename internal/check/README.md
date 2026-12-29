# check

```go
import "github.com/evcorehq/ocpp21messages/internal/check"
```

Only this module can import this package.

Package check holds the helpers that the message packages use to check the rules
of Part 2, section 1, and to report a failure in the error model of ocpp21types:
every failure is a [\*types.ValidationError] whose Field is the path of the
field in the message, in the spec spelling, such as "idTokenInfo.status".

It is internal, so it is not part of the public API.

## Reference

| Name | What it is |
| --- | --- |
| [`Class`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#Class) | Class checks a class field of a message. |
| [`ClassItems`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#ClassItems) | ClassItems checks each item of a list field of a message with Class. |
| [`Decimals`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#Decimals) | Decimals checks every decimal of a message that is sent towards the Charging Station. |
| [`Empty`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#Empty) | Empty returns a \*types.ValidationError that wraps types.ErrEmptyValue for a required field of a message that holds no value. |
| [`EnumItems`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#EnumItems) | EnumItems checks each item of a list field of enumerations with OptionalEnum. |
| [`InField`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#InField) | InField adds field to the front of the Field path of every \*types.ValidationError in err, and returns err. |
| [`Index`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#Index) | Index returns the path of the item at index in the list field, for example Index("meterValue", 0) returns "meterValue\[0\]". |
| [`Integer`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#Integer) | Integer checks an integer field whose type gives it a range, such as "integer, 0 \<= val". |
| [`IntegerItems`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#IntegerItems) | IntegerItems checks each item of a list field of integers with Integer. |
| [`Invalid`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#Invalid) | Invalid returns a \*types.ValidationError that wraps types.ErrInvalidValue for a rule of a message. |
| [`Items`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#Items) | Items checks the number of items of a list field. |
| [`OptionalClass`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#OptionalClass) | OptionalClass checks an optional class field of a message. |
| [`OptionalEnum`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#OptionalEnum) | OptionalEnum checks an optional enumeration field of a message. |
| [`OptionalInteger`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#OptionalInteger) | OptionalInteger checks an optional integer field with Integer. |
| [`RequiredEnum`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check#RequiredEnum) | RequiredEnum checks a required enumeration field of a message. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/check).
This package is part of [`ocpp21messages`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[\*types.ValidationError]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ValidationError
