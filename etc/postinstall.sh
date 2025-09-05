#!/bin/sh
# Create system user if it doesn't exist
if ! id -u picque >/dev/null 2>&1; then
    useradd --system --home /opt/picque --shell /usr/sbin/nologin picque
fi

# Make sure directories exist and are owned by the user
mkdir -p /opt/picque/web
chown -R picque:picque /opt/picque
