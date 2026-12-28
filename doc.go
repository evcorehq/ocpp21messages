// Package ocpp21messages implements the messages of OCPP 2.1 Edition 2,
// Part 2 (Specification), section 1 Messages, with the errata sheet
// 2026-09, and the rules that the spec states for their fields.
//
// This root package holds only the overview. Each message has a package of
// its own, named after the message in lower case, such as authorize or
// transactionevent. The module holds all 91 messages, checked against the
// official JSON schemas of Part 3, with fuzz, race and benchmark suites.
// v1.0.0 is the first stable release.
//
// # Scope
//
// The module holds only the messages of Part 2, section 1. The primitive
// datatypes, datatypes and enumerations, and their rules, belong to
// [github.com/evcorehq/ocpp21types]. The use cases of Part 2 describe
// behaviour and are not checked here. JSON encoding (Part 4, OCPP-J)
// belongs to the transport library, github.com/evcorehq/ocpp21j.
//
// # Messages
//
// Each message package has a Request and a Response type. Build them with
// NewRequest(RequestFields) and NewResponse(ResponseFields), which take the
// validated values of ocpp21types. A message is immutable: its fields are
// unexported, and each field has an accessor with the spec name. An
// optional field is a pointer, and nil means that the message does not
// have the field. NotifyPeriodicEventStream is a SEND message, so its
// package has no Response.
//
// Every message has the optional customData field of the JSON schemas,
// of type CustomDataType from ocpp21types.
//
// # Errors
//
// A constructor returns an error only when section 1 states a rule for
// the message, or when a class field holds a value that its ocpp21types
// constructor did not build. The error joins one *ValidationError of
// ocpp21types for each broken rule. Its Field is the path of the field in
// the message, such as "idTokenInfo.status". The package never panics,
// logs or exits.
//
// # Messages from the Charging Station
//
//   - [github.com/evcorehq/ocpp21messages/authorize] asks whether an
//     identifier may charge.
//   - [github.com/evcorehq/ocpp21messages/batteryswap] reports the batteries
//     that go in and out of a battery swap station.
//   - [github.com/evcorehq/ocpp21messages/bootnotification] announces the
//     station after a start, and asks to be accepted.
//   - [github.com/evcorehq/ocpp21messages/clearedcharginglimit] reports that
//     an external charging limit no longer applies.
//   - [github.com/evcorehq/ocpp21messages/closeperiodiceventstream] closes a
//     periodic event stream.
//   - [github.com/evcorehq/ocpp21messages/firmwarestatusnotification] reports
//     the progress of a firmware update.
//   - [github.com/evcorehq/ocpp21messages/get15118evcertificate] asks for an
//     ISO 15118 contract certificate for the vehicle.
//   - [github.com/evcorehq/ocpp21messages/getcertificatechainstatus] asks for
//     the revocation status of a chain of certificates.
//   - [github.com/evcorehq/ocpp21messages/getcertificatestatus] asks for the
//     OCSP revocation status of a certificate.
//   - [github.com/evcorehq/ocpp21messages/heartbeat] shows that the station is
//     alive, and asks for the current time.
//   - [github.com/evcorehq/ocpp21messages/logstatusnotification] reports the
//     progress of a log upload.
//   - [github.com/evcorehq/ocpp21messages/metervalues] sends meter samples
//     outside a transaction.
//   - [github.com/evcorehq/ocpp21messages/notifycharginglimit] reports a
//     charging limit set by an external system.
//   - [github.com/evcorehq/ocpp21messages/notifycustomerinformation] sends the
//     data that CustomerInformation asked for.
//   - [github.com/evcorehq/ocpp21messages/notifyderalarm] reports that a DER
//     alarm starts or ends.
//   - [github.com/evcorehq/ocpp21messages/notifyderstartstop] reports that a
//     DER control starts or stops.
//   - [github.com/evcorehq/ocpp21messages/notifydisplaymessages] sends the
//     messages that GetDisplayMessages asked for.
//   - [github.com/evcorehq/ocpp21messages/notifyevchargingneeds] passes on the
//     energy that the vehicle needs.
//   - [github.com/evcorehq/ocpp21messages/notifyevchargingschedule] passes on
//     the charging schedule that the vehicle plans.
//   - [github.com/evcorehq/ocpp21messages/notifyevent] reports events of the
//     device model and its monitors.
//   - [github.com/evcorehq/ocpp21messages/notifymonitoringreport] sends the
//     monitors that GetMonitoringReport asked for.
//   - [github.com/evcorehq/ocpp21messages/notifyperiodiceventstream] sends the
//     values of a periodic event stream, and gets no response.
//   - [github.com/evcorehq/ocpp21messages/notifyprioritycharging] reports that
//     priority charging starts or stops.
//   - [github.com/evcorehq/ocpp21messages/notifyreport] sends the variables
//     that a report asked for.
//   - [github.com/evcorehq/ocpp21messages/notifysettlement] reports the
//     settlement of a payment at the station.
//   - [github.com/evcorehq/ocpp21messages/openperiodiceventstream] opens a
//     periodic event stream for a monitored variable.
//   - [github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification]
//     reports the progress of PublishFirmware.
//   - [github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate] asks for
//     new values of a dynamic charging schedule.
//   - [github.com/evcorehq/ocpp21messages/reportchargingprofiles] sends the
//     charging profiles that GetChargingProfiles asked for.
//   - [github.com/evcorehq/ocpp21messages/reportdercontrol] sends the DER
//     controls that GetDERControl asked for.
//   - [github.com/evcorehq/ocpp21messages/reservationstatusupdate] reports
//     that a reservation expired or was removed.
//   - [github.com/evcorehq/ocpp21messages/securityeventnotification] reports a
//     security event.
//   - [github.com/evcorehq/ocpp21messages/signcertificate] asks for a
//     signature on a certificate signing request.
//   - [github.com/evcorehq/ocpp21messages/statusnotification] reports the
//     status of a connector.
//   - [github.com/evcorehq/ocpp21messages/transactionevent] reports the start,
//     an update or the end of a transaction.
//   - [github.com/evcorehq/ocpp21messages/vatnumbervalidation] asks whether a
//     VAT number is valid.
//
// # Messages from the CSMS
//
//   - [github.com/evcorehq/ocpp21messages/adjustperiodiceventstream] changes
//     how often the events of a periodic event stream arrive.
//   - [github.com/evcorehq/ocpp21messages/afrrsignal] passes on an automatic
//     frequency restoration reserve (aFRR) signal.
//   - [github.com/evcorehq/ocpp21messages/cancelreservation] cancels a
//     reservation.
//   - [github.com/evcorehq/ocpp21messages/certificatesigned] delivers the
//     certificate that the station asked for with SignCertificate.
//   - [github.com/evcorehq/ocpp21messages/changeavailability] takes the
//     station, an EVSE or a connector in or out of service.
//   - [github.com/evcorehq/ocpp21messages/changetransactiontariff] changes the
//     tariff of a running transaction.
//   - [github.com/evcorehq/ocpp21messages/clearcache] empties the
//     Authorization Cache.
//   - [github.com/evcorehq/ocpp21messages/clearchargingprofile] removes
//     charging profiles.
//   - [github.com/evcorehq/ocpp21messages/cleardercontrol] removes distributed
//     energy resource (DER) controls.
//   - [github.com/evcorehq/ocpp21messages/cleardisplaymessage] removes a
//     message from the display.
//   - [github.com/evcorehq/ocpp21messages/cleartariffs] removes the tariffs
//     that are set on the station.
//   - [github.com/evcorehq/ocpp21messages/clearvariablemonitoring] removes
//     monitors from variables.
//   - [github.com/evcorehq/ocpp21messages/costupdated] gives the running cost
//     of a transaction.
//   - [github.com/evcorehq/ocpp21messages/customerinformation] asks for the
//     data the station holds about a customer, or clears it.
//   - [github.com/evcorehq/ocpp21messages/deletecertificate] deletes a
//     certificate from the station.
//   - [github.com/evcorehq/ocpp21messages/getbasereport] asks for a predefined
//     report of the device model.
//   - [github.com/evcorehq/ocpp21messages/getchargingprofiles] asks for the
//     charging profiles that the station holds.
//   - [github.com/evcorehq/ocpp21messages/getcompositeschedule] asks for the
//     schedule that results from all charging profiles.
//   - [github.com/evcorehq/ocpp21messages/getdercontrol] asks for the DER
//     controls that the station holds.
//   - [github.com/evcorehq/ocpp21messages/getdisplaymessages] asks for the
//     messages that the station can display.
//   - [github.com/evcorehq/ocpp21messages/getinstalledcertificateids] lists
//     the certificates installed in the station.
//   - [github.com/evcorehq/ocpp21messages/getlocallistversion] asks for the
//     version of the Local Authorization List.
//   - [github.com/evcorehq/ocpp21messages/getlog] asks the station to upload a
//     log file.
//   - [github.com/evcorehq/ocpp21messages/getmonitoringreport] asks for the
//     monitors that are set.
//   - [github.com/evcorehq/ocpp21messages/getperiodiceventstream] lists the
//     open periodic event streams.
//   - [github.com/evcorehq/ocpp21messages/getreport] asks for the variables of
//     selected components.
//   - [github.com/evcorehq/ocpp21messages/gettariffs] asks for the tariffs
//     that are set on the station.
//   - [github.com/evcorehq/ocpp21messages/gettransactionstatus] asks whether
//     messages of a transaction are still in the queue.
//   - [github.com/evcorehq/ocpp21messages/getvariables] reads variables of the
//     device model.
//   - [github.com/evcorehq/ocpp21messages/installcertificate] installs a root
//     certificate.
//   - [github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer] updates
//     the energy transfer modes that the vehicle may use.
//   - [github.com/evcorehq/ocpp21messages/notifywebpaymentstarted] tells the
//     station that a driver started a web payment for an EVSE.
//   - [github.com/evcorehq/ocpp21messages/publishfirmware] makes a firmware
//     file available to the stations of a Local Controller.
//   - [github.com/evcorehq/ocpp21messages/requestbatteryswap] starts a battery
//     swap for an identifier.
//   - [github.com/evcorehq/ocpp21messages/requeststarttransaction] asks the
//     station to start a transaction.
//   - [github.com/evcorehq/ocpp21messages/requeststoptransaction] asks the
//     station to stop a transaction.
//   - [github.com/evcorehq/ocpp21messages/reservenow] reserves an EVSE for an
//     identifier.
//   - [github.com/evcorehq/ocpp21messages/reset] restarts the station or one
//     EVSE.
//   - [github.com/evcorehq/ocpp21messages/sendlocallist] sends the Local
//     Authorization List, whole or as changes.
//   - [github.com/evcorehq/ocpp21messages/setchargingprofile] sets a charging
//     profile on an EVSE.
//   - [github.com/evcorehq/ocpp21messages/setdefaulttariff] sets the default
//     tariff of an EVSE.
//   - [github.com/evcorehq/ocpp21messages/setdercontrol] sets a DER control.
//   - [github.com/evcorehq/ocpp21messages/setdisplaymessage] sets a message
//     for the display.
//   - [github.com/evcorehq/ocpp21messages/setmonitoringbase] activates a
//     predefined set of monitors.
//   - [github.com/evcorehq/ocpp21messages/setmonitoringlevel] sets the
//     severity from which the station reports events.
//   - [github.com/evcorehq/ocpp21messages/setnetworkprofile] stores a network
//     connection profile.
//   - [github.com/evcorehq/ocpp21messages/setvariablemonitoring] sets monitors
//     on variables.
//   - [github.com/evcorehq/ocpp21messages/setvariables] writes variables of
//     the device model.
//   - [github.com/evcorehq/ocpp21messages/triggermessage] asks the station to
//     send a message now.
//   - [github.com/evcorehq/ocpp21messages/unlockconnector] unlocks a
//     connector.
//   - [github.com/evcorehq/ocpp21messages/unpublishfirmware] stops the offer
//     of a published firmware file.
//   - [github.com/evcorehq/ocpp21messages/updatedynamicschedule] gives new
//     values for a dynamic charging schedule.
//   - [github.com/evcorehq/ocpp21messages/updatefirmware] asks the station to
//     download and install firmware.
//   - [github.com/evcorehq/ocpp21messages/useprioritycharging] switches a
//     transaction to priority charging, or back.
//
// # Messages from either side
//
//   - [github.com/evcorehq/ocpp21messages/datatransfer] carries data that OCPP
//     does not define, for one vendor.
package ocpp21messages
