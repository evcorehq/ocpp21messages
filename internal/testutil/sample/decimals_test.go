//go:build !functional && !integration

package sample_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/changetransactiontariff"
	"github.com/evcorehq/ocpp21messages/costupdated"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
	"github.com/evcorehq/ocpp21messages/requeststarttransaction"
	"github.com/evcorehq/ocpp21messages/setchargingprofile"
	"github.com/evcorehq/ocpp21messages/setdefaulttariff"
	"github.com/evcorehq/ocpp21messages/setdercontrol"
	"github.com/evcorehq/ocpp21messages/setvariablemonitoring"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	"github.com/evcorehq/ocpp21messages/updatedynamicschedule"
	types "github.com/evcorehq/ocpp21types"
)

// built returns the class, and stops the test when its constructor fails.
//
//nolint:ireturn // C is a type parameter, not an interface.
func built[F, C any](t *testing.T, build func(F) (C, error), fields F) C {
	t.Helper()

	class, err := build(fields)
	testutil.RequireNoError(t, err)

	return class
}

// edited returns a function that builds the message of a sample after edit.
func edited[F, M any](
	fields func() F, build func(F) (M, error), edit func(*F),
) func() error {
	return testutil.Build(func() F {
		content := fields()
		edit(&content)

		return content
	}, build)
}

// longTariff returns a tariff with seven decimal places in minCost.
//
//nolint:exhaustruct_v5 // The other fields are absent.
func longTariff(t *testing.T) types.TariffType {
	t.Helper()

	return built(t, types.NewTariffType, types.TariffTypeFields{
		TariffId: testutil.String60(),
		Currency: testutil.String3(),
		MinCost: new(built(t, types.NewPriceType, types.PriceTypeFields{
			ExclTax: new(testutil.LongDecimal()),
		})),
	})
}

// longProfile returns a TxProfile with seven decimal places in a limit.
//
//nolint:exhaustruct_v5 // The other fields are absent.
func longProfile(t *testing.T) types.ChargingProfileType {
	t.Helper()

	valid := testutil.TxProfile()
	period := built(t, types.NewChargingSchedulePeriodType,
		types.ChargingSchedulePeriodTypeFields{
			Limit: new(testutil.LongDecimal()),
		})
	schedule := built(t, types.NewChargingScheduleType,
		types.ChargingScheduleTypeFields{
			ChargingRateUnit: types.ChargingRateUnitEnumTypeW,
			ChargingSchedulePeriod: []types.ChargingSchedulePeriodType{
				period,
			},
		})

	return built(t, types.NewChargingProfileType,
		types.ChargingProfileTypeFields{
			ChargingProfilePurpose: valid.ChargingProfilePurpose(),
			ChargingProfileKind:    valid.ChargingProfileKind(),
			ChargingSchedule:       []types.ChargingScheduleType{schedule},
		})
}

// longUpdate returns a schedule update with seven decimal places in limit.
//
//nolint:exhaustruct_v5 // The other fields are absent.
func longUpdate(t *testing.T) types.ChargingScheduleUpdateType {
	t.Helper()

	return built(t, types.NewChargingScheduleUpdateType,
		types.ChargingScheduleUpdateTypeFields{
			Limit: new(testutil.LongDecimal()),
		})
}

// refused is a message with seven decimal places in one field.
type refused struct {
	build func() error
	field string
}

// checkLongDecimals checks that a message towards the Charging Station refuses
// a decimal with more than six decimal places (Part 2, Generic, section 2.1.4).
func checkLongDecimals(t *testing.T, tests map[string]refused) {
	t.Helper()

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			testutil.RequireFieldError(
				t, test.build(), test.field, types.ErrInvalidValue,
			)
		})
	}
}

// The messages with a cost or a tariff.
func TestCosts_sixDecimalPlaces(t *testing.T) {
	t.Parallel()

	const minCost = "tariff.minCost.exclTax"

	checkLongDecimals(t, map[string]refused{
		"authorize": {edited(
			sample.AuthorizeResponse, authorize.NewResponse,
			func(fields *authorize.ResponseFields) {
				fields.Tariff = new(longTariff(t))
			}), minCost},
		"changetransactiontariff": {edited(
			sample.ChangeTransactionTariffRequest,
			changetransactiontariff.NewRequest,
			func(fields *changetransactiontariff.RequestFields) {
				fields.Tariff = longTariff(t)
			}), minCost},
		"costupdated": {edited(
			sample.CostUpdatedRequest, costupdated.NewRequest,
			func(fields *costupdated.RequestFields) {
				fields.TotalCost = testutil.LongDecimal()
			}), "totalCost"},
		"setdefaulttariff": {edited(
			sample.SetDefaultTariffRequest, setdefaulttariff.NewRequest,
			func(fields *setdefaulttariff.RequestFields) {
				fields.Tariff = longTariff(t)
			}), minCost},
		"transactionevent": {edited(
			sample.TransactionEventResponse, transactionevent.NewResponse,
			func(fields *transactionevent.ResponseFields) {
				fields.TotalCost = new(testutil.LongDecimal())
			}), "totalCost"},
	})
}

// The messages with a charging schedule.
func TestSchedules_sixDecimalPlaces(t *testing.T) {
	t.Parallel()

	const limit = ".chargingSchedule[0].chargingSchedulePeriod[0].limit"

	checkLongDecimals(t, map[string]refused{
		"pulldynamicscheduleupdate": {edited(
			sample.PullDynamicScheduleUpdateResponse,
			pulldynamicscheduleupdate.NewResponse,
			func(fields *pulldynamicscheduleupdate.ResponseFields) {
				fields.ScheduleUpdate = new(longUpdate(t))
			}), "scheduleUpdate.limit"},
		"requeststarttransaction": {edited(
			sample.RequestStartTransactionRequest,
			requeststarttransaction.NewRequest,
			func(fields *requeststarttransaction.RequestFields) {
				fields.ChargingProfile = new(longProfile(t))
			}), "chargingProfile" + limit},
		"setchargingprofile": {edited(
			sample.SetChargingProfileRequest, setchargingprofile.NewRequest,
			func(fields *setchargingprofile.RequestFields) {
				fields.ChargingProfile = longProfile(t)
			}), "chargingProfile" + limit},
		"updatedynamicschedule": {edited(
			sample.UpdateDynamicScheduleRequest,
			updatedynamicschedule.NewRequest,
			func(fields *updatedynamicschedule.RequestFields) {
				fields.ScheduleUpdate = longUpdate(t)
			}), "scheduleUpdate.limit"},
	})
}

// The messages with a setting of the grid or of a monitor.
//
//nolint:exhaustruct_v5 // The other fields are absent.
func TestSettings_sixDecimalPlaces(t *testing.T) {
	t.Parallel()

	checkLongDecimals(t, map[string]refused{
		"setdercontrol": {edited(
			sample.SetDERControlRequest, setdercontrol.NewRequest,
			func(fields *setdercontrol.RequestFields) {
				fields.FixedVar = new(built(t, types.NewFixedVarType,
					types.FixedVarTypeFields{
						Setpoint: testutil.LongDecimal(),
						Unit:     types.DERUnitEnumTypeNotApplicable,
					}))
			}), "fixedVar.setpoint"},
		"setvariablemonitoring": {edited(
			sample.SetVariableMonitoringRequest,
			setvariablemonitoring.NewRequest,
			func(fields *setvariablemonitoring.RequestFields) {
				fields.SetMonitoringData = []types.SetMonitoringDataType{
					built(t, types.NewSetMonitoringDataType,
						types.SetMonitoringDataTypeFields{
							Value:     testutil.LongDecimal(),
							Type:      types.MonitorEnumTypeUpperThreshold,
							Component: testutil.ComponentType(),
							Variable:  testutil.VariableType(),
						}),
				}
			}), "setMonitoringData[0].value"},
	})
}
