package mestypes

type MesMemoryObject struct {
	storage *map[string][]byte
}

func (f MesMemoryObject) setValue(key string, value []byte) {
	(*f.storage)[key] = value
}

func (f MesMemoryObject) getValue(key string) []byte {
	return (*f.storage)[key]
}

type LongLiveProccessOpts struct {
	RebootTime         int16 `json:"rebootTime"`
	MaxInstancesNumber int16 `json:"maxInstancesNumber"`
}

type MicroProccess struct {
	Id                   string
	Name                 string               `json:"name"`
	LongLiveProccess     bool                 `json:"longLiveProccess"`
	LongLiveProccessOpts LongLiveProccessOpts `json:"longLiveProccessOpts"`
	NextMicrosProccesses *[]MicroProccess     `json:"nextMicrosProccesses"`
}

type MicroInput struct {
	Name             string `json:"name"`
	Payload          string `json:"payload"`
	StartupTrigger   bool   `json:"startupTrigger"`
	HttpTriggerPath  string `json:"httpTriggerPath"`
	MqttTriggerTopic string `json:"mqttTriggerTopic"`
	TriggeredMicro   *MicroProccess
}

type MesSetupFile struct {
	Micros                  *[]MicroProccess `json:"micros"`
	Triggers                *[]MicroInput
	RunnableHeartCheck      bool `json:"runnableHeartCheck"`
	TrustNetworkConnections bool `json:"TrustNetworkConnections"`
}

type EntireMesContext struct {
	MesMemoryObject  *MesMemoryObject
	MesConfiguration *MesSetupFile
}
