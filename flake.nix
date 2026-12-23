{
  description = "StudentOS";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";
  outputs =
    {
      self,
      nixpkgs,
    }:
    let
      devSystems = [ "aarch64-darwin" ];
      packageSystems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      forSystems = systems: nixpkgs.lib.genAttrs systems;
      version = self.rev or "dev";
    in
    {
      formatter = forSystems devSystems (system: nixpkgs.legacyPackages.${system}.nixfmt);

      packages = forSystems packageSystems (system: {
        www = import ./nixos/www.nix {
          buildpkgs = nixpkgs.legacyPackages.${system};
          inherit version;
        };
        default = self.packages.${system}.www;
      });

      nixosModules.www = import ./nixos/module.nix { inherit self; };

      # Local development shell with all required tools.
      # Use `nix develop` to open the dev shell.
      devShells = forSystems devSystems (system: {
        default = import ./nixos/shells/dev.nix {
          pkgs = nixpkgs.legacyPackages.${system};
        };
      });
    };
}
