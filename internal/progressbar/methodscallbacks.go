package progressbar

func (ep *ExtractionProgress) ProgressCallback() func() {
	return func() {
		if ep == nil || ep.program == nil {
			return
		}
		ep.program.Send(progressUpdate{globalInc: 1, groupInc: 1})
	}
}

func (ep *ExtractionProgress) PhaseCallback() func() {
	return func() {
		if ep == nil || ep.program == nil {
			return
		}
		ep.program.Send(phaseProgress{phaseInc: 1})
	}
}

func (ep *ExtractionProgress) DetailCallback() func() {
	return func() {
		if ep == nil || ep.program == nil {
			return
		}
		ep.program.Send(detailProgress{detailInc: 1})
	}
}
