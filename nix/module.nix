{
  config,
  lib,
  pkgs,
  ...
}:

let
  cfg = config.services.control;
in
{
  options.services.control = {
    enable = lib.mkEnableOption "control";

    package = lib.mkOption {
      type = lib.types.package;
      default = pkgs.callPackage ./package.nix { };
      description = "The control package to use";
    };

    flake = lib.mkOption {
      type = lib.types.path;
      description = "Path to a Nix flake with the system configuration";
    };

    settings = lib.mkOption {
      type = lib.types.submodule {
        options = {
          addr = lib.mkOption {
            type = lib.types.str;
            default = ":8080";
            decription = "Address and port the control server listens on";
          };

          read-timeout = lib.mkOption {
            type = lib.types.str;
            default = "60s";
            description = "Request read duration in the format of https://pkg.go.dev/time#ParseDuration";
          };

          write-timeout = lib.mkOption {
            type = lib.types.str;
            default = "60s";
            description = "Request write duration in the format of https://pkg.go.dev/time#ParseDuration";
          };
        };
      };
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.controld = {
      description = "System control server";
      wantedBy = [ "multi-user.target" ];

      serviceConfig =
        let
          args = [
            lib.getExe'
            cfg.package
            "controld"
          ]
          ++ (lib.cli.toCommandLineGNU { } cfg.settings)
          ++ [ cfg.flake ];
        in
        {
          ExecStart = lib.escapeShellArgs args;
        };
    };
  };
}
