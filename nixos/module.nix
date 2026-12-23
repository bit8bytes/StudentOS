{ self }:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.services.studentos-www;
in
{
  options.services.studentos-www = {
    enable = lib.mkEnableOption "studentos www";
    port = lib.mkOption {
      type = lib.types.port;
      default = 8080;
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.studentos-www = {
      description = "studentos landing page";
      wantedBy = [ "multi-user.target" ];
      serviceConfig = {
        ExecStart = "${self.packages.${pkgs.system}.studentos-www}/bin/studentos-www server --port ${toString cfg.port}";
        DynamicUser = true;
        Restart = "on-failure";
      };
    };
  };
}
