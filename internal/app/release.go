package app

import "github.com/SergioLacerda/rpg-system-rgb/internal/components/tooling"

// ReleaseArtifactPaths identifies the public PDF artifact metadata files.
type ReleaseArtifactPaths = tooling.ReleaseArtifactPaths

// SupplyChainPaths identifies the public PDF supply-chain metadata files.
type SupplyChainPaths = tooling.SupplyChainPaths

// WriteReleaseArtifactManifest writes the PDF release manifest and checksums.
func WriteReleaseArtifactManifest(paths ReleaseArtifactPaths) error {
	return tooling.WriteReleaseArtifactManifest(paths)
}

// CheckReleaseArtifacts validates published PDF release artifacts.
func CheckReleaseArtifacts(paths ReleaseArtifactPaths) error {
	return tooling.CheckReleaseArtifacts(paths)
}

// WriteReleaseSupplyChain writes the SPDX-2.3 SBOM and release provenance JSON.
func WriteReleaseSupplyChain(paths SupplyChainPaths) error {
	return tooling.WriteReleaseSupplyChain(paths)
}

// CheckReleaseSupplyChain validates SBOM digests and release provenance metadata.
func CheckReleaseSupplyChain(paths SupplyChainPaths) error {
	return tooling.CheckReleaseSupplyChain(paths)
}
