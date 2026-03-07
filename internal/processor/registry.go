package processor

import "sync"

type Registry struct {
	hsptRegistry      map[uint16]*HotspotResource
	hsptMutex         sync.RWMutex
	plstRegistry      map[uint16]*PLSTResource
	plstMutex         sync.RWMutex
	tbmpNameRegistry  map[uint16]string
	tbmpMutex         sync.RWMutex
	stackNameRegistry map[uint16]string
	stackNameMutex    sync.RWMutex
	rmapRegistry      map[uint16]*RMAPResource
	rmapMutex         sync.RWMutex

	globalCardRegistry map[uint32]*GlobalCardInfo
	globalCardMutex    sync.RWMutex

	rnameStackRegistry map[string]string
	rnameMutex         sync.RWMutex
}

func NewRegistry() *Registry {
	return &Registry{
		hsptRegistry:       make(map[uint16]*HotspotResource),
		plstRegistry:       make(map[uint16]*PLSTResource),
		tbmpNameRegistry:   make(map[uint16]string),
		stackNameRegistry:  make(map[uint16]string),
		rmapRegistry:       make(map[uint16]*RMAPResource),
		globalCardRegistry: make(map[uint32]*GlobalCardInfo),
		rnameStackRegistry: make(map[string]string),
	}
}

func (r *Registry) RegisterHotspotData(cardID uint16, hsptData *HotspotResource) {
	r.hsptMutex.Lock()
	defer r.hsptMutex.Unlock()
	r.hsptRegistry[cardID] = hsptData
}

func (r *Registry) GetHotspotData(cardID uint16) *HotspotResource {
	r.hsptMutex.RLock()
	defer r.hsptMutex.RUnlock()
	return r.hsptRegistry[cardID]
}

func (r *Registry) PopHotspotData(cardID uint16) *HotspotResource {
	r.hsptMutex.Lock()
	defer r.hsptMutex.Unlock()
	data := r.hsptRegistry[cardID]
	delete(r.hsptRegistry, cardID)
	return data
}

func (r *Registry) RegisterPLSTData(cardID uint16, plstData *PLSTResource) {
	r.plstMutex.Lock()
	defer r.plstMutex.Unlock()
	r.plstRegistry[cardID] = plstData
}

func (r *Registry) GetPLSTData(cardID uint16) *PLSTResource {
	r.plstMutex.RLock()
	defer r.plstMutex.RUnlock()
	return r.plstRegistry[cardID]
}

func (r *Registry) PopPLSTData(cardID uint16) *PLSTResource {
	r.plstMutex.Lock()
	defer r.plstMutex.Unlock()
	data := r.plstRegistry[cardID]
	delete(r.plstRegistry, cardID)
	return data
}

func (r *Registry) RegisterTBMPName(tbmpID uint16, name string) {
	r.tbmpMutex.Lock()
	defer r.tbmpMutex.Unlock()
	r.tbmpNameRegistry[tbmpID] = name
}

func (r *Registry) GetTBMPName(tbmpID uint16) string {
	r.tbmpMutex.RLock()
	defer r.tbmpMutex.RUnlock()
	return r.tbmpNameRegistry[tbmpID]
}

func (r *Registry) RegisterStackName(recordIndex uint16, name string) {
	r.stackNameMutex.Lock()
	defer r.stackNameMutex.Unlock()
	r.stackNameRegistry[recordIndex] = name
}

func (r *Registry) GetStackNameByRecord(recordIndex uint16) string {
	r.stackNameMutex.RLock()
	defer r.stackNameMutex.RUnlock()
	return r.stackNameRegistry[recordIndex]
}

func (r *Registry) RegisterRMAPData(resourceID uint16, rmapData *RMAPResource) {
	r.rmapMutex.Lock()
	defer r.rmapMutex.Unlock()
	r.rmapRegistry[resourceID] = rmapData
}

func (r *Registry) GetRMAPData(resourceID uint16) *RMAPResource {
	r.rmapMutex.RLock()
	defer r.rmapMutex.RUnlock()
	return r.rmapRegistry[resourceID]
}

func (r *Registry) RegisterGlobalCardInfo(cardCode uint32, info *GlobalCardInfo) {
	r.globalCardMutex.Lock()
	defer r.globalCardMutex.Unlock()
	r.globalCardRegistry[cardCode] = info
}

func (r *Registry) GetGlobalCardInfo(cardCode uint32) *GlobalCardInfo {
	r.globalCardMutex.RLock()
	defer r.globalCardMutex.RUnlock()
	return r.globalCardRegistry[cardCode]
}

func (r *Registry) GetCardCodeByStackAndID(stackName string, cardID uint16) uint32 {
	r.globalCardMutex.RLock()
	defer r.globalCardMutex.RUnlock()

	for _, cardInfo := range r.globalCardRegistry {
		if cardInfo.StackName == stackName && cardInfo.CardID == cardID {
			return cardInfo.CardCode
		}
	}

	return generateMockCardCode(stackName, cardID)
}

func (r *Registry) GetAllGlobalCardMappings() map[uint32]*GlobalCardInfo {
	r.globalCardMutex.RLock()
	defer r.globalCardMutex.RUnlock()

	result := make(map[uint32]*GlobalCardInfo)
	for k, v := range r.globalCardRegistry {
		result[k] = v
	}
	return result
}

func (r *Registry) RegisterRNAMEMapping(rname string, stackName string) {
	r.rnameMutex.Lock()
	defer r.rnameMutex.Unlock()
	r.rnameStackRegistry[rname] = stackName
}

func (r *Registry) GetStackNameByRNAME(rname string) string {
	r.rnameMutex.RLock()
	defer r.rnameMutex.RUnlock()
	return r.rnameStackRegistry[rname]
}

func (r *Registry) ClearPerArchiveRegistries() {
	r.hsptMutex.Lock()
	r.hsptRegistry = make(map[uint16]*HotspotResource)
	r.hsptMutex.Unlock()

	r.plstMutex.Lock()
	r.plstRegistry = make(map[uint16]*PLSTResource)
	r.plstMutex.Unlock()

	r.tbmpMutex.Lock()
	r.tbmpNameRegistry = make(map[uint16]string)
	r.tbmpMutex.Unlock()

	r.stackNameMutex.Lock()
	r.stackNameRegistry = make(map[uint16]string)
	r.stackNameMutex.Unlock()

	r.rmapMutex.Lock()
	r.rmapRegistry = make(map[uint16]*RMAPResource)
	r.rmapMutex.Unlock()
}
