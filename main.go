package main

import (
	"encoding/json"
	"fmt"
	mestypes "mitra-embedded-monitoring-system/MEStypes"
	"mitra-embedded-monitoring-system/shared/constants"
	"mitra-embedded-monitoring-system/shared/singleton"
	"os"
)

func main() {
	configFileBytes, err := os.ReadFile(constants.MESSetupFile)

	if err != nil {
		panic(fmt.Sprintf("%sERROR AT MES SETUP FILE READ. ERROR MESSAGE -> %s", constants.MESSetupErrorHeader, err.Error()))
	}

	configFilePointer := &mestypes.MesSetupFile{}

	err = json.Unmarshal(configFileBytes, &configFilePointer)

	if err != nil {
		panic(fmt.Sprintf("%s%s", constants.MESSetupErrorHeader, err))
	}

	singleton.SetMESSetupFile(configFilePointer)
}
