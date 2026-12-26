{
  description = "gigahost-go: Go API client, CLI and Terraform provider for gigahost.no";

  # Pins live in .tack/pins.toml (`recomposable = true`); these placeholders
  # only let plain flakes `follows` them (manic-systems/tack#260).
  inputs = {
    empty = {
      url = "file+https://raw.githubusercontent.com/NixOS/nixpkgs/619c39f6eac5d1ed6b8f073a9414baf7034b2356/nixos/tests/empty-file";
      flake = false;
    };
    nixpkgs.follows = "empty";
    go.follows = "empty";
    flake-utils.follows = "empty";
  };

  outputs =
    { self, ... }@args:
    let
      inputs = (import ./.tack) {
        overrides = args.tackOverrides or { };
        flakeInputs = args;
      };
      inherit (inputs) nixpkgs flake-utils kranix;
      kn = kranix.lib;
      callApp = pkgs: kn.callGoApp pkgs inputs.go ./package.nix { };
      common = pkgs: {
        inherit pkgs;
        root = ./.;
        pname = "gigahost";
        inherit (callApp pkgs) vendorHash proxyVendor;
        goSource = inputs.go;
        package = callApp pkgs;
        # Archived evidence: its .go copies are not part of the module.
        excludeSrc = [ ./docs ];
        prettier = true;
        treefmtExtra.settings.global.excludes = [
          "docs/**"
          "**/testdata/**"
        ];
        # The root go.mod replaces the client module with ./client.
        extraSrc = [ ./client/go.mod ];
      };
    in
    {
      overlays.default = final: _: { gigahost = callApp final; };
    }
    # Not eachDefaultSystem: it still lists x86_64-darwin, which nixpkgs
    # 26.11 dropped, so evaluating any output for it throws.
    // flake-utils.lib.eachSystem [ "x86_64-linux" "aarch64-linux" "aarch64-darwin" ] (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};

        common' = common pkgs;
        tools = kn.goDevTools common';

        buildDeps = [
          pkgs.git
          tools.go
        ];

        devDeps =
          with pkgs;
          buildDeps
          ++ [
            # Go tooling built on the pinned Go
            tools.golangci-lint
            tools.gofumpt
            tools.gopls
            gotestsum
            gotests
            goreleaser

            # Formatters / pre-commit stack
            prek
            prettier
            nixfmt
            python314Packages.mdformat

            # OpenTofu is the primary driver for local provider
            # development. The Terraform binary is closed-source
            # (BUSL-1.1); OpenTofu is a compatible MPL-licensed fork and
            # speaks the same plugin protocol, so the provider works
            # unmodified against either.
            opentofu

            # Utilities
            ripgrep
            jq
            yq-go
            graphviz
          ];
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = devDeps ++ [
            # Helper: recompute vendor sha for buildGoModule.
            (pkgs.writeShellScriptBin "nix-vendor-sri" ''
              set -euo pipefail
              OUT=$(mktemp -d -t nar-hash-XXXXXX)
              trap 'chmod -R u+w "$OUT"; rm -rf "$OUT"' EXIT
              GOMODCACHE="$OUT" GOFLAGS=-mod=mod go mod download
              ${pkgs.nix}/bin/nix hash path --type sha256 --sri "$OUT/cache/download"
            '')

            # Helper: bulk-upgrade direct module deps.
            (pkgs.writeShellScriptBin "go-mod-update-all" ''
              set -euo pipefail
              ${pkgs.ripgrep}/bin/rg '^\t' go.mod | ${pkgs.ripgrep}/bin/rg -v indirect | ${pkgs.gawk}/bin/awk '{print $1}' | ${pkgs.findutils}/bin/xargs go get -u
              go mod tidy
            '')
          ];

          shellHook = ''
            export PATH="$PWD/result/bin:$PATH"
            export CGO_ENABLED=0
            # Never fetch a toolchain. A go.mod ahead of the pinned Go must be a
            # clear error, not a silent download from go.dev outside the store.
            export GOTOOLCHAIN=local
          '';
        };

        formatter = kn.formatter common';

        # Go CI gate, one job per check (see .github/workflows).
        # ./... stops at the nested client module, so each check names it.
        checks = {
          build = common'.package;
          gotest = kn.goTest (
            common'
            // {
              goRace = true;
              testPackages = "./... github.com/kradalby/gigahost-go/client/...";
            }
          );
          golangci-lint = kn.goLint (
            common'
            // {
              golangciLint = pkgs.writeShellScriptBin "golangci-lint" ''
                set -e
                ${tools.golangci-lint}/bin/golangci-lint "$@"
                cd client
                ${tools.golangci-lint}/bin/golangci-lint "$@"
              '';
            }
          );
          formatting = kn.goFormat common';
        };

        packages.default = common'.package;

        # Workflow apps replace the Makefile: `nix run .#test`, `.#lint`, etc.
        # Each runs in the caller's working directory with the pinned dev
        # toolchain on PATH, so they need no `nix develop` wrapper.
        apps =
          let
            binPath = pkgs.lib.makeBinPath devDeps;
            # `nix flake check` warns about apps without a meta.description.
            mkApp =
              name: description: text:
              flake-utils.lib.mkApp {
                drv = pkgs.writeShellScriptBin name ''
                  set -euo pipefail
                  export PATH="${binPath}:$PATH"
                  export CGO_ENABLED=0
                  export GOTOOLCHAIN=local
                  ${text}
                '';
              }
              // {
                meta = { inherit description; };
              };
            pkgApp =
              drv: flake-utils.lib.mkApp { inherit drv; } // { meta = { inherit (drv.meta) description; }; };
          in
          {
            default = pkgApp common'.package;

            test = mkApp "test" "Run the unit tests with -race" ''
              # -race needs cgo, which mkApp turns off for reproducible builds.
              export CGO_ENABLED=1 PATH="${pkgs.stdenv.cc}/bin:$PATH"
              go test -race ./... github.com/kradalby/gigahost-go/client/...
            '';

            test-acc = mkApp "test-acc" "Run the provider acceptance tests against the live API" ''
              export TF_ACC=1
              export TF_ACC_TERRAFORM_PATH="''${TF_ACC_TERRAFORM_PATH:-$(command -v tofu)}"
              export TF_ACC_PROVIDER_NAMESPACE=hashicorp
              export TF_ACC_PROVIDER_HOST=registry.opentofu.org
              # A failed or interrupted run skips its own destroy; sweep so
              # nothing keeps billing.
              # Lets the sweeper find unnamed test servers by creation time.
              export GIGAHOST_TEST_SWEEP_SINCE="$(date +%s)"
              trap 'go test ./tfprovider/ -sweep=all -timeout 20m' EXIT
              go test -v -timeout 30m ./tfprovider/... "$@"
            '';

            test-acc-repeat =
              mkApp "test-acc-repeat" "Repeat provider acceptance tests and record stability evidence"
                ''
                  exec ${pkgs.python3}/bin/python3 scripts/test-acc-repeat.py "$@"
                '';

            test-e2e = mkApp "test-e2e" "Run the live end-to-end suites" ''
              go test -tags e2e -v -timeout 30m ./e2e/... ./cli/...
            '';

            lint = mkApp "lint" "Run golangci-lint" ''
              golangci-lint run --timeout=10m ./...
              (cd client && golangci-lint run --timeout=10m ./...)
            '';

            fmt = mkApp "fmt" "Format Go sources" ''
              gofumpt -w .
              golangci-lint run --fix --timeout=10m ./... || true
              (cd client && golangci-lint run --fix --timeout=10m ./...) || true
            '';

            tidy = mkApp "tidy" "Run go mod tidy" ''
              go mod tidy
              (cd client && go mod tidy)
            '';

            generate = mkApp "generate" "Run go generate" ''
              go generate ./...
            '';
          };
      }
    );
}
