let
  inputs = import ./.tack;
  pkgs = inputs.nixpkgs.legacyPackages.${builtins.currentSystem};
in
pkgs.mkShell {
  packages = with pkgs; [
    bashInteractive
    go
    gofumpt
    gopls
    delve
    govulncheck

  ];
  shellHook = ''
    export CGO_CFLAGS="-U_FORTIFY_SOURCE"
    export CGO_CXXFLAGS="-U_FORTIFY_SOURCE"
    export PATH=$PATH:~/go/bin
  '';
}
