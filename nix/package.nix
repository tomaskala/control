{
  lib,
  buildGoModule,
  version,
  src ? lib.cleanSource ../.,
}:

buildGoModule {
  pname = "control";
  inherit version src;
  subPackages = [
    "cmd/control"
    "cmd/controld"
  ];
  vendorHash = null;
  meta.mainProgram = "control";
}
