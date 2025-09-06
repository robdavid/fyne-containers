FROM mcr.microsoft.com/devcontainers/go:1-bullseye

# Set the correct region
RUN echo "en_GB.UTF-8 UTF-8" >> /etc/locale.gen && locale-gen
ENV LANG=en_GB.UTF-8

# Drop in starship configuration.
COPY assets/starship.toml /home/vscode/.config/starship.toml
COPY assets/starship.sh /etc/profile.d/starship.sh
RUN cat /etc/profile.d/starship.sh >> /etc/bashrc

# Install packages for Fyne
RUN apt update -y && apt install -y gcc libgl1-mesa-dev xorg-dev libxkbcommon-dev


