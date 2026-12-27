# Val

Un personaje animado que habla. Recibe la voz de una llamada y dibuja en tiempo real a quien la dice: mueve los labios
con cada sonido, gesticula, cambia de cara y sostiene el teléfono como en una selfie.

**[Pruébala en tu navegador](https://srsergi0.github.io/val/)**, con tu micrófono o con cualquier audio.

Es un programa aparte: no sabe nada de llamadas ni necesita otras bibliotecas. Cualquier aplicación que pueda abrir un
programa y leer su salida puede usarlo.

## Compilar

Necesita Go 1.26:

```
go build -o val .
```

## Usar con whatsapp-mcp

Crea `video.json` en la carpeta de la sesión, junto a `voice.json`:

```json
{ "command": ["/ruta/a/val"] }
```

En la siguiente llamada, `request_video` muestra a Val. No hace falta reiniciar el puente.

## Tu propio personaje

```
val creator
```

Abre la dirección que aparece, diseña el personaje y guárdalo: desde entonces sustituye a Val. Para tener varios, usa
`val -character /ruta/ana.json creator` y pon la misma opción en `video.json`:

```json
{ "command": ["/ruta/a/val", "-character", "/ruta/ana.json"] }
```

Los personajes propios se dibujan todavía con el motor plano; el de Val es el de volumen.

## Conectarlo a otra aplicación

**`val describe`** escribe una línea JSON y termina:

| Campo | Significado |
| --- | --- |
| `faces`, `poses` | Nombre y descripción de cada cara y postura que se puede pedir |
| `voice`, `instructions` | Voz y forma de hablar del personaje propio, si las tiene |

**`val run`** dibuja hasta que se cierra su entrada.

- **Salida:** imágenes seguidas de 360×640 en `yuv420p`, 24 por segundo, sin cabeceras (345.600 bytes cada una).
- **Entrada:** una línea JSON por cada cambio, con uno o varios de estos campos:

| Campo | Significado |
| --- | --- |
| `voice` | Lo que empieza a sonar ahora, en base64: PCM de 16 bits, mono, 16 kHz. Envíalo cada 60 ms, también vacío. Son 960 muestras y, si ya se conocen, hasta 1.700 más de lo que sigue, para adelantar los labios |
| `waiting` | `true` mientras busca una respuesta: se queda pensando |
| `leaving` | `true` cuando se despide |
| `face`, `pose` | Una cara, una postura o ambas durante 6 segundos |

Para verlo sin ninguna llamada (Ctrl+C para salir):

```
val run | ffplay -f rawvideo -pixel_format yuv420p -video_size 360x640 -framerate 24 -
```

## Cómo está hecho

- `avatar3d.go`, `painter.go` y `brush.go`: volumen que parece un dibujo plano. Cada pieza se proyecta y solo se rellena
  su contorno con un color, de atrás hacia delante.
- `avatar.go` y `avatar_val.json`: poses, muelles y el motor plano de los personajes propios.
- `mouth.go` y `avatar_lips.json`: una red pequeña, entrenada con voces sintéticas en español, reconoce cada sonido.
- `avatar_custom.go`, `creator.go` y `creator.html`: el creador de personajes.
- `web/` y `main_js.go`: la página de prueba, con el mismo motor compilado a WebAssembly. `sh web/build.sh site` la deja
  en `site/`; hay que abrirla desde un servidor web.

Licencia MIT.
