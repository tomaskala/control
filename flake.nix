{
  description = "control";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { self, nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];

      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});

      version = "0+git${self.lastModifiedDate}.g${self.shortRev or self.dirtyShortRev or "unknown"}";
    in
    {
      packages = forAllSystems (
        pkgs:
        let
          control = pkgs.callPackage ./nix/package.nix {
            src = self;
            inherit version;
          };
        in
        {
          default = control;
          inherit control;
        }
      );

      nixosModules.default = { pkgs, lib, ... }: {
        imports = [ ./nix/module.nix ];

        config.services.control.package =
          lib.mkDefault
            self.packages.${pkgs.stdenv.hostPlatform.system}.control;
      };
    };
}
