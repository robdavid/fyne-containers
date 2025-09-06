let
    pkgs = import <nixpkgs> {};
in pkgs.mkShell {
    packages = with pkgs; [
        libGL
        pkg-config 
        xorg.libX11.dev 
        xorg.libXcursor 
        xorg.libXi 
        xorg.libXinerama 
        xorg.libXrandr 
        xorg.libXxf86vm 
        libxkbcommon 
        wayland
    ];
    # Required to support local debug
    CGO_CFLAGS = "-O2 -g -Wno-error";
}