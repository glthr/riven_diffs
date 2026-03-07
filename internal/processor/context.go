package processor

type Processor struct {
	registry *Registry
	exporter *HTMLExporter
}

func NewProcessor() *Processor {
	registry := NewRegistry()
	return &Processor{
		registry: registry,
		exporter: NewHTMLExporter(registry),
	}
}

func (p *Processor) Registry() *Registry {
	return p.registry
}

func (p *Processor) Exporter() *HTMLExporter {
	return p.exporter
}

func (p *Processor) ClearPerArchiveRegistries() {
	p.registry.ClearPerArchiveRegistries()
}

func (p *Processor) ResetCardCollection() {
	p.exporter.ResetCardCollection()
}

func (p *Processor) AddCardToCollection(stackName string, cardID uint32, cardName, fileName, cardDir string) {
	p.exporter.AddCardToCollection(stackName, cardID, cardName, fileName, cardDir)
}

func (p *Processor) GetNavigationMenu(stackName string, cardID uint32, cardDir string) []NavigationItem {
	return p.exporter.GetNavigationMenu(stackName, cardID, cardDir)
}

func (p *Processor) PopulateNavigationMenuFromCARDs(rootDir string) {
	p.exporter.PopulateNavigationMenuFromCARDs(rootDir)
}

func (p *Processor) ExportCardFromXML(xmlCard interface{}, cardFile string) error {
	return p.exporter.ExportCardFromXML(xmlCard, cardFile)
}

func (p *Processor) GenerateCardTableHTML(outputDir string) error {
	return generateCardTableHTML(p.registry, outputDir)
}

func (p *Processor) GenerateStackGroupedHTMLTable(outputDir string) error {
	return generateStackGroupedHTMLTable(p.registry, outputDir)
}
