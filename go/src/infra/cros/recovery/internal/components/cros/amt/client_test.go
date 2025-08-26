// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows
// +build !windows

package amt

import (
	"context"
	"strconv"
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestFindIntInResponse(t *testing.T) {
	response := "<foo><bar><TestTag>123</TestTag></bar></foo>"
	resint, _ := findIntInResponse(response, "TestTag")
	assert.That(t, resint, should.Equal(123))
}

func TestFindStringInResponse(t *testing.T) {
	response := "<foo><bar><TestTag>ABC</TestTag></bar></foo>"
	resstr, _ := findStringInResponse(response, "TestTag")
	assert.That(t, resstr, should.Equal("ABC"))
}

func TestFindReturnValue(t *testing.T) {
	response := `<?xml version="1.0" encoding="UTF-8"?><a:Envelope xmlns:a="http://www.w3.org/2003/05/soap-envelope" xmlns:b="http://schemas.xmlsoap.org/ws/2004/08/addressing" xmlns:c="http://schemas.dmtf.org/wbem/wsman/1/wsman.xsd" xmlns:d="http://schemas.xmlsoap.org/ws/2005/02/trust" xmlns:e="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd" xmlns:f="http://schemas.dmtf.org/wbem/wsman/1/cimbinding.xsd" xmlns:g="http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/CIM_PowerManagementService" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><a:Header><b:To>http://schemas.xmlsoap.org/ws/2004/08/addressing/role/anonymous</b:To><b:RelatesTo>uuid:2ff63a59-c845-4477-b633-02878ed55fd0</b:RelatesTo><b:Action a:mustUnderstand="true">http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/CIM_PowerManagementService/RequestPowerStateChangeResponse</b:Action><b:MessageID>uuid:00000000-8086-8086-8086-000000000010</b:MessageID><c:ResourceURI>http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/CIM_PowerManagementService</c:ResourceURI></a:Header><a:Body><g:RequestPowerStateChange_OUTPUT><g:ReturnValue>0</g:ReturnValue></g:RequestPowerStateChange_OUTPUT></a:Body></a:Envelope>`
	retvalue, _ := findReturnValue(response)

	assert.That(t, retvalue, should.Equal(0))
}

func TestFindPowerState(t *testing.T) {
	response := `<?xml version="1.0" encoding="UTF-8"?><a:Envelope xmlns:a="http://www.w3.org/2003/05/soap-envelope" xmlns:b="http://schemas.xmlsoap.org/ws/2004/08/addressing" xmlns:c="http://schemas.dmtf.org/wbem/wsman/1/wsman.xsd" xmlns:d="http://schemas.xmlsoap.org/ws/2005/02/trust" xmlns:e="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd" xmlns:f="http://schemas.dmtf.org/wbem/wsman/1/cimbinding.xsd" xmlns:g="http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/CIM_AssociatedPowerManagementService" xmlns:h="http://schemas.dmtf.org/wbem/wscim/1/common" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><a:Header><b:To>http://schemas.xmlsoap.org/ws/2004/08/addressing/role/anonymous</b:To><b:RelatesTo>uuid:e12c6258-06ec-4225-9516-5730f9b0ccd2</b:RelatesTo><b:Action a:mustUnderstand="true">http://schemas.xmlsoap.org/ws/2004/09/transfer/GetResponse</b:Action><b:MessageID>uuid:00000000-8086-8086-8086-000000000080</b:MessageID><c:ResourceURI>http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/CIM_AssociatedPowerManagementService</c:ResourceURI></a:Header><a:Body><g:CIM_AssociatedPowerManagementService><g:AvailableRequestedPowerStates>10</g:AvailableRequestedPowerStates><g:AvailableRequestedPowerStates>8</g:AvailableRequestedPowerStates><g:AvailableRequestedPowerStates>5</g:AvailableRequestedPowerStates><g:AvailableRequestedPowerStates>11</g:AvailableRequestedPowerStates><g:PowerState>2</g:PowerState><g:RequestedPowerState>2</g:RequestedPowerState><g:ServiceProvided><b:Address>http://schemas.xmlsoap.org/ws/2004/08/addressing/role/anonymous</b:Address><b:ReferenceParameters><c:ResourceURI>http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/CIM_PowerManagementService</c:ResourceURI><c:SelectorSet><c:Selector Name="CreationClassName">CIM_PowerManagementService</c:Selector><c:Selector Name="Name">Intel(r) AMT Power Management Service</c:Selector><c:Selector Name="SystemCreationClassName">CIM_ComputerSystem</c:Selector><c:Selector Name="SystemName">Intel(r) AMT</c:Selector></c:SelectorSet></b:ReferenceParameters></g:ServiceProvided><g:UserOfService><b:Address>http://schemas.xmlsoap.org/ws/2004/08/addressing/role/anonymous</b:Address><b:ReferenceParameters><c:ResourceURI>http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/CIM_ComputerSystem</c:ResourceURI><c:SelectorSet><c:Selector Name="CreationClassName">CIM_ComputerSystem</c:Selector><c:Selector Name="Name">ManagedSystem</c:Selector></c:SelectorSet></b:ReferenceParameters></g:UserOfService></g:CIM_AssociatedPowerManagementService></a:Body></a:Envelope>`
	pstate, _ := findPowerState(response)

	assert.That(t, pstate, should.Equal(2))
}

func TestFindBIOSVersion(t *testing.T) {
	response := `<?xml version="1.0" encoding="UTF-8"?><a:Envelope xmlns:a="http://www.w3.org/2003/05/soap-envelope" xmlns:b="http://schemas.xmlsoap.org/ws/2004/08/addressing" xmlns:c="http://schemas.dmtf.org/wbem/wsman/1/wsman.xsd" xmlns:d="http://schemas.xmlsoap.org/ws/2005/02/trust" xmlns:e="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd" xmlns:f="http://schemas.dmtf.org/wbem/wsman/1/cimbinding.xsd" xmlns:g="http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/CIM_BIOSElement" xmlns:h="http://schemas.dmtf.org/wbem/wscim/1/common" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><a:Header><b:To>http://schemas.xmlsoap.org/ws/2004/08/addressing/role/anonymous</b:To><b:RelatesTo>uuid:93a1239f-81d4-41e1-832e-8294f97b2d0c</b:RelatesTo><b:Action a:mustUnderstand="true">http://schemas.xmlsoap.org/ws/2004/09/transfer/GetResponse</b:Action><b:MessageID>uuid:00000000-8086-8086-8086-000000000090</b:MessageID><c:ResourceURI>http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/CIM_BIOSElement</c:ResourceURI></a:Header><a:Body><g:CIM_BIOSElement><g:ElementName>Primary BIOS</g:ElementName><g:Manufacturer>American Megatrends International, LLC.</g:Manufacturer><g:Name>Primary BIOS</g:Name><g:OperationalStatus>0</g:OperationalStatus><g:PrimaryBIOS>true</g:PrimaryBIOS><g:ReleaseDate><h:Datetime>2023-11-08T00:00:00Z</h:Datetime></g:ReleaseDate><g:SoftwareElementID>1.07</g:SoftwareElementID><g:SoftwareElementState>2</g:SoftwareElementState><g:TargetOperatingSystem>66</g:TargetOperatingSystem><g:Version>1.07</g:Version></g:CIM_BIOSElement></a:Body></a:Envelope>`

	version, _ := findBIOSVersion(response)

	assert.That(t, version, should.Equal("1.07"))
}

func TestNewAmtClient(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	testCases := []struct {
		useTLSValue bool
		expectedURI string
	}{
		{
			true,
			"https://192.168.231.123:16993/wsman",
		},
		{
			false,
			"http://192.168.231.123:16992/wsman",
		},
	}
	for _, tt := range testCases {
		t.Run(strconv.FormatBool(tt.useTLSValue), func(t *testing.T) {
			t.Parallel()
			amt := NewAMTClient(ctx, "192.168.231.123", "admin", "P@ssword123", tt.useTLSValue)
			assert.That(t, amt.uri(), should.Equal(tt.expectedURI))
		})
	}
}

func TestParseURI(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		testName    string
		providedStr string
		expectedStr string
	}{
		{
			"With path and query string",
			"https://192.168.231.123:16993/path?abc=123",
			"/path?abc=123",
		},
		{
			"Without path or query string",
			"http://192.168.231.123:16992",
			"/",
		},
	}
	for _, tt := range testCases {
		t.Run(tt.testName, func(t *testing.T) {
			t.Parallel()
			uri, err := parseURI(tt.providedStr)
			assert.NoErr(t, err)
			assert.That(t, uri, should.Equal(tt.expectedStr))
		})
	}
}
