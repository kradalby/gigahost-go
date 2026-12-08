# callPackage-style, so `.override { buildGoModule = …; }` swaps the Go.
{ lib, buildGoModule }:
buildGoModule (finalAttrs: {
  pname = "gigahost";
  version = "0-unstable-2026-12-01";
  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.difference (lib.fileset.unions [
      ./go.mod
      ./go.sum
      # The root go.mod replaces the client module with ./client.
      ./client/go.mod
      (lib.fileset.fileFilter (f: f.hasExt "go") ./.)
      # tfprovider tests read the client's fixtures.
      ./client/testdata
    ]) ./docs; # archived evidence: its .go copies are not part of the module
  };
  # proxyVendor keeps the replaced ./client module out of the hash, so client
  # edits do not change it. Recompute after go.mod/go.sum changes.
  vendorHash = "sha256-epYiYALRMHE8nr15GDTjp0m70dhTyOq3+y5VxHMcNxA=";
  proxyVendor = true;
  # Nested module: the root ./... cannot build or test it.
  excludedPackages = [ "./client" ];
  ldflags = [
    "-s"
    "-w"
    "-X main.version=${finalAttrs.version}"
  ];
  meta = {
    description = "Go API client and CLI for gigahost.no";
    homepage = "https://github.com/kradalby/gigahost-go";
    license = lib.licenses.eupl12;
    mainProgram = "gigahost";
  };
})
