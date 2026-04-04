#!/bin/bash

set -e

URL="https://github.com/Ivan-Martins-DevProjects/QuickMaven/releases/latest/download/quick"

command -v curl >/dev/null 2>&1 || {
  echo "curl não está instalado"
  exit 1
}

echo "Baixando CLI..."
curl -L $URL -o quick

chmod +x quick
sudo mv quick /usr/local/bin/

echo "Instalado com sucesso!"
