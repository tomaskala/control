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

    user = lib.mkOption {
      type = lib.types.str;
      default = "control";
      description = "User account under which the control server runs";
    };

    group = lib.mkOption {
      type = lib.types.str;
      default = "control";
      description = "Group under which the control server runs";
    };

    dataDir = lib.mkOption {
      type = lib.types.path;
      default = "control";
      description = "Data directory under /var/lib of the control server";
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
    users.users = lib.mkIf (cfg.user == "control") {
      control = {
        isSystemUser = true;
        group = cfg.group;
        home = "/var/lib/${cfg.dataDir}";
      };
    };

    users.groups = lib.mkIf (cfg.group == "control") {
      control = { };
    };

    nix.settings.allowed-users = lib.mkIf (cfg.user == "control") [
      "control"
    ];

    systemd.services.controld = {
      description = "System control server";
      after = [ "network.target" ];
      wantedBy = [ "multi-user.target" ];

      serviceConfig = {
        Type = "simple";
        User = cfg.user;
        Group = cfg.group;
        StateDirectory = cfg.dataDir;
        WorkingDirectory = "/var/lib/${cfg.dataDir}";
        ExecStart =
          let
            args = [
              lib.getExe'
              cfg.package
              "controld"
            ]
            ++ (lib.cli.toCommandLineGNU { } cfg.settings)
            ++ [ cfg.flake ];
          in lib.escapeShellArgs args;
        Restart = "on-failure";
      };
    };
  };
}
