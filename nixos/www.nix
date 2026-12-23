{
  buildpkgs,
  version,
  pname ? "studentos-www",
}:
buildpkgs.buildGoModule {
  pname = pname;
  version = version;
  src = ./..;

  vendorHash = null;

  subPackages = [ "cmd/www" ];

  ldflags = [
    "-s"
    "-w"
    "-X main.revision=${version}"
  ];

  env = {
    CGO_ENABLED = "0";
  };

  postInstall = ''
    mv $out/bin/www $out/bin/studentos-www
  '';

  doCheck = true;
  checkFlags = [ "-short" ];

  meta = with buildpkgs.lib; {
    description = "Landing page for student-os.de";
    homepage = "https://student-os.de";
    maintainers = with maintainers; [
      tobiasgleiter
    ];
  };
}
