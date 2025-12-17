// Copyright Tharsis Labs Ltd.(Evmos)
// SPDX-License-Identifier:ENCL-1.0(https://github.com/evmos/evmos/blob/main/LICENSE)

package tests

import (
	transfertypes "github.com/cosmos/ibc-go/v8/modules/apps/transfer/types"
)

var (
	UosmoDenomtrace = transfertypes.DenomTrace{
		Path:      "transfer/channel-0",
		BaseDenom: "uosmo",
	}
	UosmoIbcdenom = UosmoDenomtrace.IBCDenom()

	UatomDenomtrace = transfertypes.DenomTrace{
		Path:      "transfer/channel-1",
		BaseDenom: "uatom",
	}
	UatomIbcdenom = UatomDenomtrace.IBCDenom()

	UevmosDenomtrace = transfertypes.DenomTrace{
		Path:      "transfer/channel-0",
		BaseDenom: "aevmos",
	}
	UevmosIbcdenom = UevmosDenomtrace.IBCDenom()

	UatomOsmoDenomtrace = transfertypes.DenomTrace{
		Path:      "transfer/channel-0/transfer/channel-1",
		BaseDenom: "uatom",
	}
	UatomOsmoIbcdenom = UatomOsmoDenomtrace.IBCDenom()

	BaseDenom: "sgc",
	Display:   "sgc",
	Name:      "SGC",
	Symbol:    "SGC",
	DenomUnits: []*banktypes.DenomUnit{
		{
			Denom:    "sgc",
			Exponent: 0,
			Aliases:  []string{"atto sgc"},
		},
		{
			Denom:    "sgc",
			Exponent: 18,
		},
	},
}

var SgcDenomtrace = transfertypes.DenomTrace{
	Path:      "transfer/channel-0",
	BaseDenom: "sgc",
}
var SgcIbcdenom = SgcDenomtrace.IBCDenom()
)
