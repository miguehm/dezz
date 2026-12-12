# dezz

Busca pistas en Deezer desde la terminal con un TUI interactivo. El link del
resultado seleccionado se copia al portapapeles con `Enter` (pensado para
Termux), y al salir la terminal conserva el contenido que había antes.

## Instalación en Termux

```bash
pkg install golang termux-api
go install github.com/miguehm/dezz@latest
```

O desde el código:

```bash
git clone https://github.com/miguehm/dezz.git
cd dezz
go build -o $PREFIX/bin/dezz .
```

`termux-api` es necesario para que `termux-clipboard-set` funcione (recuerda
tener instalada también la app **Termux:API**).

## Uso

```bash
dezz                                    # abre el campo de búsqueda
dezz daft punk                          # busca directamente
dezz -n 50 "random access memories"     # más resultados
dezz -n 5 daft punk | less              # modo plano (sin TUI)
dezz -quiet daft punk                   # no imprime la confirmación al salir
```

### Teclas

| Tecla | Acción |
|---|---|
| `↑` `↓` / `k` `j` | mover la selección |
| `PgUp` `PgDn` / `Home` `End` | navegación rápida |
| `Enter` / `c` | copiar el link del resultado y salir |
| `o` | abrir el link en el navegador |
| `/` | editar la búsqueda |
| `r` | reintentar (si falló la red) |
| `q` / `Esc` / `Ctrl+C` | salir sin copiar |

### Portapapeles

Se usa la primera herramienta disponible, pasando el texto por stdin:

1. `termux-clipboard-set` (Termux)
2. `wl-copy` (Wayland)
3. `xclip -selection clipboard`
4. `xsel --clipboard --input`
5. `pbcopy` (macOS)

Si no hay ninguna, el TUI lo indica y sugiere `pkg install termux-api`.

## Terminal

El TUI usa el **buffer alterno**: mientras está abierto ocupa una pantalla
aparte y, al salir, restaura exactamente lo que había antes (comandos, prompt y
scrollback). Después imprime una sola línea de confirmación:

```
✓ Copiado al portapapeles: https://www.deezer.com/track/67238732
```

Con `-quiet` no se imprime nada al salir.

## Desarrollo

```bash
go test ./...
go vet ./...
go build -o dezz .
```

Estructura:

```
main.go                     entrada, flags y modo plano
internal/deezer/            cliente de la API de Deezer
internal/clipboard/         copia con fallback por plataforma
internal/ui/                modelo Bubble Tea (lista, teclas, estilos)
```

La búsqueda usa la API pública `https://api.deezer.com/search`.
