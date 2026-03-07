package progressbar

func (ep *ExtractionProgress) SetHeader(text string) {
	if ep == nil || ep.program == nil {
		return
	}
	ep.program.Send(headerUpdate{text: text})
}

func (ep *ExtractionProgress) NewGroup(name string, steps int) {
	if ep == nil || ep.program == nil {
		return
	}
	ep.program.Send(groupUpdate{label: name, total: steps})
}

func (ep *ExtractionProgress) FinishGroup() {
	if ep == nil || ep.program == nil {
		return
	}
	ep.program.Send(groupUpdate{label: "", total: 0})
}

func (ep *ExtractionProgress) NewPhase(label string, steps int) {
	if ep == nil || ep.program == nil {
		return
	}
	ep.program.Send(phaseUpdate{label: label, total: steps})
}

func (ep *ExtractionProgress) FinishPhase() {
	if ep == nil || ep.program == nil {
		return
	}
	ep.program.Send(phaseUpdate{label: "", total: 0})
}
