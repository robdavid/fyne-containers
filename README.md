# Dev container experiment

This an experiment in using [dev containers](https://code.visualstudio.com/docs/devcontainers/containers) for developing GUI apps, in this case with the Go [Fyne](https://fyne.io/) framework.

The container installs the pre-requisites for Fyne development under Linux. Along with Go and the required libraries for Fyne, the [Starship](https://starship.rs/) CLI prompt is also installed via a [dev container feature](https://containers.dev/features), along with some prompt configuration installed via the Dockerfile. As yet, I haven't found a way to have the prompt automatically active when the container is entered, short of forking the feature repo. As it is, you must manually run:

```bash
eval $(starship init bash)
```

There is also support for Nix and `shell.nix`, but this is just a curiosity. Although the Nix dependencies allow the app to compile, the resulting binary won't run successfully in the context of the underlying Debian OS. However, The Nix approach should in theory work fine for CLI or server side apps where they have no dependencies on the graphical stack.
