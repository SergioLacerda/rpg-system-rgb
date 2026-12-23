package maker

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ExportFileStat records size metrics for one exported chat-loading Markdown file.
type ExportFileStat struct {
	Name  string
	Lines int
	Words int
}

// ExportResult summarizes a generated compact chat-loading pack.
type ExportResult struct {
	OutDir string
	Files  []ExportFileStat
}

// ExportOptions configures compact chat-pack compilation.
// Locale may be "en", "pt-br", or "" (auto-detected from batch content).
// ExcludeFutureCast omits undated-future ranked NPCs (FUTURO_NAO_DATADO).
type ExportOptions struct {
	Locale            string
	ExcludeFutureCast bool
}

type packLabels struct {
	bootTitle       string
	packIDLabel     string
	contextHeading  string
	coreDesc        string
	castDesc        string
	techDesc        string
	rulesHeading    string
	rulesBullets    []string
	coreTitle       string
	indexHeading    string
	resolvedHeading string
	mysteriesTitle  string
	castTitle       string
	factionsTitle   string
	coreCastTitle   string
	futureCastTitle string
	techTitle       string
	itemsTitle      string
	locationsTitle  string
	inferredTag     string
	visualLabel     string
	variantsLabel   string
	conflictsLabel  string
	depsLabel       string
}

// ExportChatPack condenses a Maker BatchInput into four token-efficient
// Markdown files using auto-detected locale settings.
func ExportChatPack(batch BatchInput, outDir string) (ExportResult, error) {
	return ExportChatPackWithOptions(batch, outDir, ExportOptions{})
}

// ExportChatPackWithOptions condenses a Maker BatchInput into four
// token-efficient, lossless Markdown files configured by opts.
func ExportChatPackWithOptions(batch BatchInput, outDir string, opts ExportOptions) (ExportResult, error) {
	if strings.TrimSpace(outDir) == "" {
		return ExportResult{}, fmt.Errorf("maker export: out dir must not be empty")
	}
	if len(batch.EntityPackages) == 0 {
		return ExportResult{}, fmt.Errorf("maker export: batch has no entity_packages")
	}
	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return ExportResult{}, err
	}

	labels := resolvePackLabels(batch, opts.Locale)
	visMap := indexVisualsByEntity(batch.VisualObservations)
	pkgs := filterExportEntities(batch.EntityPackages, opts.ExcludeFutureCast)
	byType := groupEntitiesByType(pkgs)
	coreCast, futureCast := splitCastByEra(byType["npc"])

	files := buildPackFiles(batch, pkgs, byType, coreCast, futureCast, visMap, labels)
	return writePackFiles(outDir, files)
}

func filterExportEntities(pkgs []EntityPackage, excludeFuture bool) []EntityPackage {
	if !excludeFuture {
		return pkgs
	}
	out := make([]EntityPackage, 0, len(pkgs))
	for _, p := range pkgs {
		if p.EntityType == "npc" && isFutureRankedNPC(p) {
			continue
		}
		out = append(out, p)
	}
	return out
}

type packFile struct {
	name    string
	content string
}

func buildPackFiles(
	batch BatchInput,
	pkgs []EntityPackage,
	byType map[string][]EntityPackage,
	coreCast, futureCast []EntityPackage,
	visMap map[string][]VisualObservation,
	labels packLabels,
) []packFile {
	return []packFile{
		{"00_BOOT_PROMPT.md", renderBootPrompt(batch.ReportID, labels)},
		{"01_CORE_AND_RULES.md", renderCoreAndRules(byType["other"], pkgs, batch.ConflictReports, labels)},
		{"02_CAST_AND_FACTIONS.md", renderSectionPack(labels.castTitle, []entityGroup{
			{labels.factionsTitle, byType["faction"]},
			{labels.coreCastTitle, coreCast},
			{labels.futureCastTitle, futureCast},
		}, visMap, labels)},
		{"03_TECH_AND_LOCATIONS.md", renderSectionPack(labels.techTitle, []entityGroup{
			{labels.itemsTitle, byType["item"]},
			{labels.locationsTitle, byType["location"]},
		}, visMap, labels)},
	}
}

func writePackFiles(outDir string, files []packFile) (ExportResult, error) {
	res := ExportResult{OutDir: outDir, Files: make([]ExportFileStat, 0, len(files))}
	for _, f := range files {
		data := []byte(f.content)
		if err := os.WriteFile(filepath.Join(outDir, f.name), data, 0o644); err != nil { //nolint:gosec // G306: rendered Markdown export artifact.
			return ExportResult{}, err
		}
		res.Files = append(res.Files, ExportFileStat{
			Name:  f.name,
			Lines: countTextLines(data),
			Words: len(bytes.Fields(data)),
		})
	}
	return res, nil
}

// RenderExportSummary formats ExportResult for CLI display.
func RenderExportSummary(res ExportResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Maker Chat Pack Exported: %s\n\n", res.OutDir)
	totalLines, totalWords := 0, 0
	for _, f := range res.Files {
		totalLines += f.Lines
		totalWords += f.Words
		fmt.Fprintf(&b, "- `%s`: %d lines · %d words (~%d tokens)\n", f.Name, f.Lines, f.Words, estimateTokens(f.Words))
	}
	fmt.Fprintf(&b, "\n**Total:** %d files · %d lines · %d words (~%d tokens)\n", len(res.Files), totalLines, totalWords, estimateTokens(totalWords))
	return b.String()
}

type entityGroup struct {
	title string
	items []EntityPackage
}

func estimateTokens(words int) int {
	return (words*4 + 2) / 3
}

func indexVisualsByEntity(obs []VisualObservation) map[string][]VisualObservation {
	out := make(map[string][]VisualObservation)
	for _, o := range obs {
		if o.LinkedEntity != "" {
			out[o.LinkedEntity] = append(out[o.LinkedEntity], o)
		}
	}
	return out
}

func groupEntitiesByType(pkgs []EntityPackage) map[string][]EntityPackage {
	out := make(map[string][]EntityPackage)
	for _, p := range pkgs {
		out[p.EntityType] = append(out[p.EntityType], p)
	}
	return out
}

func splitCastByEra(npcs []EntityPackage) (core, future []EntityPackage) {
	for _, p := range npcs {
		if isFutureRankedNPC(p) {
			future = append(future, p)
			continue
		}
		core = append(core, p)
	}
	return core, future
}

func isFutureRankedNPC(p EntityPackage) bool {
	for _, f := range p.ExplicitFacts {
		if strings.Contains(f.Value, "FUTURO_NAO_DATADO") {
			return true
		}
	}
	return false
}

func resolvePackLabels(batch BatchInput, explicit string) packLabels {
	locale := strings.ToLower(strings.TrimSpace(explicit))
	if locale == "" {
		locale = detectBatchLocale(batch)
	}
	if locale == "pt-br" || locale == "pt" {
		return ptBRPackLabels()
	}
	return enPackLabels()
}

func detectBatchLocale(batch BatchInput) string {
	ptMarkers := []string{"ção", "ões", "não", "são", "campanha", "facção", "habilidade"}
	hits := 0
	for _, p := range batch.EntityPackages {
		for _, f := range p.ExplicitFacts {
			lower := strings.ToLower(f.Value)
			if containsAny(lower, ptMarkers) {
				hits++
			}
			if hits >= 2 {
				return "pt-br"
			}
		}
	}
	return "en"
}

func containsAny(s string, needles []string) bool {
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}

func enPackLabels() packLabels {
	return packLabels{
		bootTitle:      "# Boot Prompt — Chat Loading Instructions",
		packIDLabel:    "Pack ID",
		contextHeading: "## Context Files",
		coreDesc:       "cosmology, phenomenology, timeline, rules, resolved decisions, and open mysteries.",
		castDesc:       "factions, characters, variants, capabilities, limits, and visual notes.",
		techDesc:       "items, gear, technologies, and locations.",
		rulesHeading:   "## Operating Constraints",
		rulesBullets: []string{
			"Treat these attached files as canonical truth; do not contradict stated facts.",
			"Do not invent answers for items listed under **Open / Unresolved Mysteries**.",
			"Keep visual notes strictly descriptive (appearance only; text governs facts).",
			"Never assume decisive protagonist actions; pause and ask when a decision is pending.",
		},
		coreTitle:       "Core Canon, Timeline & Rules",
		indexHeading:    "## Index",
		resolvedHeading: "## Resolved Decisions",
		mysteriesTitle:  "## Open / Unresolved Mysteries (Do Not Invent)",
		castTitle:       "Cast & Factions",
		factionsTitle:   "Factions",
		coreCastTitle:   "Characters (Core & Active Cast)",
		futureCastTitle: "Ranked Dossiers (Undated Future)",
		techTitle:       "Tech, Items & Locations",
		itemsTitle:      "Items & Technology",
		locationsTitle:  "Locations & Layers",
		inferredTag:     "inferred",
		visualLabel:     "visual_reference",
		variantsLabel:   "variants",
		conflictsLabel:  "conflicts",
		depsLabel:       "canonical_dependencies",
	}
}

func ptBRPackLabels() packLabels {
	return packLabels{
		bootTitle:      "# Prompt de Inicialização — Carregamento de Contexto",
		packIDLabel:    "ID do Pacote",
		contextHeading: "## Arquivos de Contexto",
		coreDesc:       "cosmologia, fenomenologia, cronologia, regras, decisões resolvidas e mistérios em aberto.",
		castDesc:       "facções, personagens, variantes, capacidades, limites e referências visuais.", //nolint:misspell // Portuguese label.
		techDesc:       "itens, equipamentos, tecnologias e locais.",
		rulesHeading:   "## Restrições Operacionais",
		rulesBullets: []string{
			"Trate estes arquivos como verdade canônica; não contradiga fatos declarados.",
			"Não invente respostas para itens listados em **Mistérios em Aberto / Não Resolvidos**.",
			"Mantenha notas visuais estritamente descritivas (apenas aparência; texto governa fatos).",
			"Nunca presuma ações decisivas dos protagonistas; pause e pergunte quando houver decisão pendente.", //nolint:misspell // Portuguese constraint.
		},
		coreTitle:       "Cânone Central, Cronologia e Regras",
		indexHeading:    "## Índice",
		resolvedHeading: "## Decisões Resolvidas",
		mysteriesTitle:  "## Mistérios em Aberto / Não Resolvidos (Não Inventar)",
		castTitle:       "Elenco e Facções",
		factionsTitle:   "Facções",
		coreCastTitle:   "Personagens (Elenco Principal e Ativo)",
		futureCastTitle: "Dossiês Rankeados (Futuro Não Datado)",
		techTitle:       "Tecnologia, Itens e Locais",
		itemsTitle:      "Itens e Tecnologia",
		locationsTitle:  "Locais e Camadas",
		inferredTag:     "inferido",
		visualLabel:     "referencia_visual",
		variantsLabel:   "variantes", //nolint:misspell // Portuguese label.
		conflictsLabel:  "conflitos",
		depsLabel:       "dependencias_canonicas", //nolint:misspell // Portuguese label.
	}
}

func renderBootPrompt(reportID string, labels packLabels) string {
	var b strings.Builder
	b.WriteString(labels.bootTitle + "\n\n")
	fmt.Fprintf(&b, "%s: `%s`\n\n", labels.packIDLabel, reportID)
	b.WriteString(labels.contextHeading + "\n\n")
	fmt.Fprintf(&b, "1. `01_CORE_AND_RULES.md` — %s\n", labels.coreDesc)
	fmt.Fprintf(&b, "2. `02_CAST_AND_FACTIONS.md` — %s\n", labels.castDesc)
	fmt.Fprintf(&b, "3. `03_TECH_AND_LOCATIONS.md` — %s\n\n", labels.techDesc)
	b.WriteString(labels.rulesHeading + "\n\n")
	for _, line := range labels.rulesBullets {
		fmt.Fprintf(&b, "- %s\n", line)
	}
	return b.String()
}

func renderCoreAndRules(others, all []EntityPackage, reports []ConflictReport, labels packLabels) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", labels.coreTitle)
	writeCompactTOC(&b, others, labels.indexHeading)
	for _, p := range others {
		writeCompactEntity(&b, p, nil, labels)
	}
	writeResolvedDecisions(&b, reports, labels.resolvedHeading)
	writeOpenMysteries(&b, all, labels.mysteriesTitle)
	return b.String()
}

func renderSectionPack(title string, groups []entityGroup, visMap map[string][]VisualObservation, labels packLabels) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", title)
	b.WriteString(labels.indexHeading + "\n\n")
	for _, g := range groups {
		for _, p := range g.items {
			fmt.Fprintf(&b, "- `%s` (%s)\n", p.ID, g.title)
		}
	}
	b.WriteString("\n")
	for _, g := range groups {
		if len(g.items) == 0 {
			continue
		}
		fmt.Fprintf(&b, "## %s\n\n", g.title)
		for _, p := range g.items {
			writeCompactEntity(&b, p, visMap[p.ID], labels)
		}
	}
	return b.String()
}

func writeCompactTOC(b *strings.Builder, pkgs []EntityPackage, indexHeading string) {
	if len(pkgs) == 0 {
		return
	}
	b.WriteString(indexHeading + "\n\n")
	for _, p := range pkgs {
		fmt.Fprintf(b, "- `%s`\n", p.ID)
	}
	b.WriteString("\n")
}

func writeCompactEntity(b *strings.Builder, p EntityPackage, visuals []VisualObservation, labels packLabels) {
	fmt.Fprintf(b, "### %s\n\n", p.ID)
	for _, f := range p.ExplicitFacts {
		fmt.Fprintf(b, "- **%s:** %s\n", f.Field, f.Value)
	}
	for _, inf := range p.InferredSuggestions {
		fmt.Fprintf(b, "- **%s** *(%s, %s)*: %s\n", inf.Field, labels.inferredTag, inf.Confidence, inf.Value)
	}
	writeEntityMetadataLines(b, p, labels)
	writeVisualLine(b, visuals, labels.visualLabel)
	b.WriteString("\n")
}

func writeEntityMetadataLines(b *strings.Builder, p EntityPackage, labels packLabels) {
	if len(p.Variants) > 0 {
		parts := make([]string, 0, len(p.Variants))
		for _, v := range p.Variants {
			parts = append(parts, fmt.Sprintf("%s: %s", v.Label, v.Summary))
		}
		fmt.Fprintf(b, "- **%s:** %s\n", labels.variantsLabel, strings.Join(parts, " | "))
	}
	if len(p.Conflicts) > 0 {
		fmt.Fprintf(b, "- **%s:** %s\n", labels.conflictsLabel, strings.Join(p.Conflicts, ", "))
	}
	if len(p.CanonicalDeps) > 0 {
		fmt.Fprintf(b, "- **%s:** %s\n", labels.depsLabel, strings.Join(p.CanonicalDeps, ", "))
	}
}

func writeVisualLine(b *strings.Builder, visuals []VisualObservation, label string) {
	if len(visuals) == 0 {
		return
	}
	obsParts := make([]string, 0, len(visuals))
	for _, v := range visuals {
		facts := formatAppearanceFacts(v.AppearanceFacts)
		if facts != "" {
			obsParts = append(obsParts, facts)
		}
	}
	if len(obsParts) > 0 {
		fmt.Fprintf(b, "- **%s:** %s\n", label, strings.Join(obsParts, " | "))
	}
}

func formatAppearanceFacts(facts []AppearanceFact) string {
	parts := make([]string, 0, len(facts))
	for _, f := range facts {
		parts = append(parts, fmt.Sprintf("%s: %s", f.Field, f.Value))
	}
	return strings.Join(parts, "; ")
}

func writeResolvedDecisions(b *strings.Builder, reports []ConflictReport, heading string) {
	var lines []string
	for _, r := range reports {
		if r.Resolution == "unresolved" || r.Resolution == "" {
			continue
		}
		lines = append(lines, fmt.Sprintf("- `%s` (**%s**, %s): %s", r.ID, r.Field, r.Resolution, r.ResolutionNote))
	}
	if len(lines) == 0 {
		return
	}
	b.WriteString(heading + "\n\n")
	for _, line := range lines {
		b.WriteString(line + "\n")
	}
	b.WriteString("\n")
}

func writeOpenMysteries(b *strings.Builder, all []EntityPackage, heading string) {
	var lines []string
	for _, p := range all {
		for _, u := range p.UnresolvedFields {
			lines = append(lines, fmt.Sprintf("- `%s` — **%s:** %s", p.ID, u.Field, u.Reason))
		}
	}
	if len(lines) == 0 {
		return
	}
	b.WriteString(heading + "\n\n")
	for _, line := range lines {
		b.WriteString(line + "\n")
	}
}
