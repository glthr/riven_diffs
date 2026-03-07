package progressbar

func (ep *ExtractionProgress) NewDetail(label string, steps int) {
	if ep == nil || ep.program == nil {
		return
	}
	ep.program.Send(detailUpdate{label: label, total: steps})
}

func (ep *ExtractionProgress) SetDetailLabel(label string) {
	if ep == nil || ep.program == nil {
		return
	}
	ep.program.Send(detailUpdate{label: label, total: -1})
}

func (ep *ExtractionProgress) FinishDetail() {
	if ep == nil || ep.program == nil {
		return
	}
	ep.program.Send(detailUpdate{label: "", total: 0})
}
