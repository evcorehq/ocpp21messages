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
func longUpdate(t *testing.T) types.ChargingScheduleUpdateType {
	t.Helper()

	return built(t, types.NewChargingScheduleUpdateType,
		types.ChargingScheduleUpdateTypeFields{
			Limit: new(testutil.LongDecimal()),
		})
}

// Every message towards the Charging Station that can hold a decimal refuses
// one with more than six decimal places (Part 2, Generic, section 2.1.4).
//
//nolint:funlen // one entry for each message
func TestDecimals_towardsStation(t *testing.T) {
	t.Parallel()

	const limit = ".chargingSchedule[0].chargingSchedulePeriod[0].limit"

	for name, test := range map[string]struct {
		build func() error
		field string
	}{
		"authorize": {edited(
			sample.AuthorizeResponse, authorize.NewResponse,
			func(fields *authorize.ResponseFields) {
				fields.Tariff = new(longTariff(t))
			}), "tariff.minCost.exclTax"},
		"changetransactiontariff": {edited(
			sample.ChangeTransactionTariffRequest,
			changetransactiontariff.NewRequest,
			func(fields *changetransactiontariff.RequestFields) {
				fields.Tariff = longTariff(t)
			}), "tariff.minCost.exclTax"},
		"costupdated": {edited(
			sample.CostUpdatedRequest, costupdated.NewRequest,
			func(fields *costupdated.RequestFields) {
				fields.TotalCost = testutil.LongDecimal()
			}), "totalCost"},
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
		"setdefaulttariff": {edited(
			sample.SetDefaultTariffRequest, setdefaulttariff.NewRequest,
			func(fields *setdefaulttariff.RequestFields) {
				fields.Tariff = longTariff(t)
			}), "tariff.minCost.exclTax"},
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
		"transactionevent": {edited(
			sample.TransactionEventResponse, transactionevent.NewResponse,
			func(fields *transactionevent.ResponseFields) {
				fields.TotalCost = new(testutil.LongDecimal())
			}), "totalCost"},
		"updatedynamicschedule": {edited(
			sample.UpdateDynamicScheduleRequest,
			updatedynamicschedule.NewRequest,
			func(fields *updatedynamicschedule.RequestFields) {
				fields.ScheduleUpdate = longUpdate(t)
			}), "scheduleUpdate.limit"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			testutil.RequireFieldError(
				t, test.build(), test.field, types.ErrInvalidValue,
			)
		})
	}
}
