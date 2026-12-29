#!/bin/zsh
# Подвійний клік: запускає гру і відкриває її на ноутбуці. Закрийте вікно, щоб вимкнути.
cd "${0:A:h}"
[[ -x gra ]] || { echo "Спершу зберіть гру: ./build.sh"; read; exit 1 }
(sleep 1; open http://localhost:8240) &
curl -s -o /dev/null http://localhost:8240 && { echo "Гра вже запущена"; wait; exit }
exec caffeinate -dis ./gra
