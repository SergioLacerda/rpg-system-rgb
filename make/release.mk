##@ Release Artifacts (PDF/Skill)

.PHONY: pdf-publish release-artifact-manifest release-artifact-check pdf-regression-check release-supply-chain release-supply-chain-check pdf-editorial-check release-skill-manifest release-skill-check

pdf-publish: FORCE ## Publish a provided PDF into the downloads directory
	@test -n "$(PDF_SRC)" || { echo "PDF_SRC is required"; exit 1; }
	@test -f "$(PDF_SRC)" || { echo "PDF_SRC not found: $(PDF_SRC)"; exit 1; }
	@test "$(PDF_LOCALE)" = "pt-br" -o "$(PDF_LOCALE)" = "en" || { echo "PDF_LOCALE must be pt-br or en"; exit 1; }
	mkdir -p "$(PDF_PUBLIC_DIR)"
	cp "$(PDF_SRC)" "$(PDF_PUBLIC_DIR)/$(PDF_BASENAME)-$(PDF_VERSION)-$(PDF_LOCALE).pdf"
	cp "$(PDF_SRC)" "$(PDF_PUBLIC_DIR)/$(PDF_BASENAME)-latest-$(PDF_LOCALE).pdf"
	@printf '%s\n' "published $(PDF_PUBLIC_DIR)/$(PDF_BASENAME)-$(PDF_VERSION)-$(PDF_LOCALE).pdf"
	@printf '%s\n' "updated $(PDF_PUBLIC_DIR)/$(PDF_BASENAME)-latest-$(PDF_LOCALE).pdf"

release-artifact-manifest: FORCE ## Write release PDF manifest and checksums
	$(GOENV) $(GO) run ./cmd/rgb release manifest --public-dir "$(PDF_PUBLIC_DIR)" --basename "$(PDF_BASENAME)" --version "$(PDF_VERSION)" --manifest "$(RELEASE_MANIFEST)" --checksums "$(RELEASE_CHECKSUMS)"

release-artifact-check: FORCE ## Validate release PDF manifest and checksums
	$(GOENV) $(GO) run ./cmd/rgb release check --public-dir "$(PDF_PUBLIC_DIR)" --basename "$(PDF_BASENAME)" --version "$(PDF_VERSION)" --manifest "$(RELEASE_MANIFEST)" --checksums "$(RELEASE_CHECKSUMS)"

pdf-regression-check: FORCE ## Validate a candidate PDF renderer's output against the shipped baseline (manual — not part of check/release-check; see ADR-017)
	$(GOENV) $(GO) run ./cmd/rgb release pdf-regression-check --baseline-dir "$(PDF_PUBLIC_DIR)" --candidate-dir "$(PDF_REGRESSION_CANDIDATE_DIR)" --basename "$(PDF_BASENAME)" --version "$(PDF_VERSION)" $(PDF_REGRESSION_FLAGS)

release-supply-chain: FORCE ## Write release SBOM and provenance metadata
	$(GOENV) $(GO) run ./cmd/rgb release supply-chain --public-dir "$(PDF_PUBLIC_DIR)" --basename "$(PDF_BASENAME)" --version "$(PDF_VERSION)" --manifest "$(RELEASE_MANIFEST)" --checksums "$(RELEASE_CHECKSUMS)" --sbom "$(RELEASE_SBOM)" --provenance "$(RELEASE_PROVENANCE)"

release-supply-chain-check: FORCE ## Validate release SBOM and provenance metadata
	$(GOENV) $(GO) run ./cmd/rgb release supply-chain-check --public-dir "$(PDF_PUBLIC_DIR)" --basename "$(PDF_BASENAME)" --version "$(PDF_VERSION)" --manifest "$(RELEASE_MANIFEST)" --checksums "$(RELEASE_CHECKSUMS)" --sbom "$(RELEASE_SBOM)" --provenance "$(RELEASE_PROVENANCE)"

pdf-editorial-check: release-artifact-check release-supply-chain-check FORCE ## Validate PDF editorial smoke, raster, and supply-chain checks
	@echo "pdf-editorial-check: all gates passed"

release-skill-manifest: FORCE ## Write release skill .zip manifests and checksums
	$(GOENV) $(GO) run ./cmd/rgb release skill-manifest --public-dir "$(PDF_PUBLIC_DIR)" --name "$(SKILL_NAME)" --version "$(SKILL_VERSION)" --manifest "$(SKILL_MANIFEST)" --checksums "$(SKILL_CHECKSUMS)"
	$(GOENV) $(GO) run ./cmd/rgb release skill-manifest --public-dir "$(PDF_PUBLIC_DIR)" --name "$(MAKER_SKILL_NAME)" --version "$(MAKER_SKILL_VERSION)" --manifest "$(MAKER_SKILL_MANIFEST)" --checksums "$(MAKER_SKILL_CHECKSUMS)"

release-skill-check: FORCE ## Validate release skill .zip manifests and checksums
	$(GOENV) $(GO) run ./cmd/rgb release skill-check --public-dir "$(PDF_PUBLIC_DIR)" --name "$(SKILL_NAME)" --version "$(SKILL_VERSION)" --manifest "$(SKILL_MANIFEST)" --checksums "$(SKILL_CHECKSUMS)"
	$(GOENV) $(GO) run ./cmd/rgb release skill-check --public-dir "$(PDF_PUBLIC_DIR)" --name "$(MAKER_SKILL_NAME)" --version "$(MAKER_SKILL_VERSION)" --manifest "$(MAKER_SKILL_MANIFEST)" --checksums "$(MAKER_SKILL_CHECKSUMS)"

# --- Namespaced aliases (additive, non-breaking) ---
.PHONY: release.pdf-publish release.artifact-manifest release.artifact-check release.pdf-regression-check \
  release.supply-chain release.supply-chain-check release.pdf-editorial-check \
  release.skill-manifest release.skill-check
release.pdf-publish: pdf-publish
release.artifact-manifest: release-artifact-manifest
release.artifact-check: release-artifact-check
release.pdf-regression-check: pdf-regression-check
release.supply-chain: release-supply-chain
release.supply-chain-check: release-supply-chain-check
release.pdf-editorial-check: pdf-editorial-check
release.skill-manifest: release-skill-manifest
release.skill-check: release-skill-check
