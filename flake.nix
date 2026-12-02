{
  description = "control";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { nixpkgs, ... }:
  let
    systems = [
      "x86_64-linux"
      "aarch64-linux"
    ];

    forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
  in
  {
    packages = forAllSystems (pkgs: {
      control = pkgs.buildGoModule {
        pname = "control";
        version = "0.1.0";
        src = ./.;
        subPackages = [ "cmd/control" ];
        vendorHash = null;
        meta.mainProgram = "control";
      };
    });
  };
}
