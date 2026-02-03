package singleton

import mestypes "mitra-embedded-monitoring-system/MEStypes"

var mes *mestypes.EntireMesContext = &mestypes.EntireMesContext{
	MesMemoryObject: &mestypes.MesMemoryObject{},
}

func GetMesContext() *mestypes.EntireMesContext {
	return mes
}

func SetMESSetupFile(setupFile *mestypes.MesSetupFile) {
	mes.MesConfiguration = setupFile
}
