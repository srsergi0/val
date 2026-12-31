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

## Personajes

| Nombre | Cómo es |
| --- | --- |
| `val` | Curiosa y despierta, con gorro de lana |
| `cora` | Tranquila e irónica. Su pelo es un globo de diálogo |
| `noa` | 25 años, pícara y sin prisa. Dibujada como un juego de la primera PlayStation |
| `sumi` | 25 años, seria y de pocas palabras. Dibujada con tinta: la pared y los signos cambian con lo que siente |
| `nela` | Serena y curiosa: escucha de verdad. Formas planas sin contorno, y unas orejas enormes que también gesticulan |
| `vera` | 28 años, secretaria ejecutiva: cálida, clara y con todo bajo control. Formas lisas, una nube de pelo y un corte de luz en diagonal |
| `mora` | 26 años, ilustradora: optimista y rápida, lo explica todo con imágenes. Moño que se mece, gafas rojas redondas y jersey de cuello alto |

Se elige con `-character`, y sin él sale Val:

```json
{ "command": ["/ruta/a/val", "-character", "noa"] }
```

## Horizontal, para una webcam

Con `-horizontal` dibuja a 1136×640 en lugar de 360×640, como la cámara de una laptop sobre la mesa: a quien está sentada
se la ve desde el pecho, un poco desde abajo, y detrás asoma el techo. Como nadie la sostiene, la imagen no tiembla
y gesticula con las dos manos; en vertical solo tiene una libre.

```json
{ "command": ["/ruta/a/val", "-character", "vera", "-horizontal"] }
```

Es para programas que leen `size`. Las llamadas de whatsapp-mcp solo admiten la vertical.

## Tu propio personaje

```
val creator
```

Abre la dirección que aparece, diseña el personaje y guárdalo: desde entonces sustituye a Val. Para tener varios, usa
`val -character /ruta/ana.json creator` y pon la misma opción en `video.json`:

```json
{ "command": ["/ruta/a/val", "-character", "/ruta/ana.json"] }
```

Los personajes propios se dibujan todavía con el motor plano; los incluidos tienen volumen.

## Conectarlo a otra aplicación

**`val describe`** escribe una línea JSON y termina:

| Campo | Significado |
| --- | --- |
| `faces`, `poses` | Nombre y descripción de cada cara y postura que se puede pedir |
| `size` | Ancho y alto de las imágenes |
| `voice`, `instructions` | Voz y forma de hablar del personaje, si las tiene |

**`val run`** dibuja hasta que se cierra su entrada.

- **Salida:** imágenes seguidas de 360×640 en `yuv420p`, 24 por segundo, sin cabeceras (345.600 bytes cada una). Con
  `-horizontal`, de 1136×640 (1.090.560 bytes).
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
- `looks.go` y `avatar_cora.json`: carácter de cada personaje incluido, y forma, colores y cara de Val y Cora.
- `actor.go`: la actuación, sin dibujo: gestos, muelles, brazo y mano libres, labios que pide la voz y cámara en mano.
  Un personaje con otro estilo la incluye y solo dice cómo se dibuja; `characters`, en `looks.go`, lo da a conocer.
- `hand.go`: la mano de todas: palma, nudillos en arco, tres huesos por dedo y pulgar. Cada motor solo la dibuja.
- `noa.go` y `noa/`: el dibujo de Noa, con pocos triángulos y una textura pequeña, dibujado a 180×320 y ampliado.
  `noa/build.py` genera la malla, la textura, los ojos y las bocas (necesita numpy y Pillow).
- `ink.go`, `sumi.go` y `sumi_sign.go`: un pincel de contorno irregular y colores planos, Sumi y sus signos de cómic.
- `styles.go` y `pixels.go`: los estilos. Un personaje dice una vez de qué piezas está hecho, de atrás hacia delante, y
  cada estilo las dibuja: `flat`, siluetas de un color; `blocks`, triángulos en una imagen pequeña, con luz y textura
  (PlayStation) o con una paleta corta (8 bits). Nela, Vera y Mora usan `flat`; `blocks` espera
  a un personaje que lo pida, y mientras tanto lo prueba `nela_test.go`.
- `nela.go`: Nela. Los volúmenes de `painter.go` con la actuación de `actor.go`: cráneo, mandíbula, orejas y melena.
- `vera.go`: Vera, también con volúmenes, y con el pelo y la luz como formas planas. `vera_design.go` dibuja su lámina: cuerpo entero con
  los brazos abiertos, huesos y manos. `val -character vera design > vera.png` la guarda.
- `mora.go`: Mora. Actúa y habla como Vera, con otro dibujo: luz por pasos, el jersey de Nela con su sombra y un moño que se mece.
- `rooms.go` y `feelings.go`: los cuartos, y cómo reacciona cada uno a lo que ella siente: el tiempo en la ventana de Val,
  el cactus de Cora, la tele de Noa, el sonido en los cuadros de Nela, el reloj y la ciudad de Vera, las formas y el retrato
  de Mora. En calma no se mueve nada ni se vuelve a pintar.
- `near.go`: brazos, mangas y posturas de las que se ven de cerca: Nela, Vera y Mora.
- `avatar.go` y `avatar_val.json`: poses, muelles y el motor plano de los personajes propios.
- `mouth.go` y `avatar_lips.json`: una red pequeña, entrenada con voces sintéticas en español, reconoce cada sonido.
- `avatar_custom.go`, `creator.go` y `creator.html`: el creador de personajes.
- `web/` y `main_js.go`: la página de prueba, con el mismo motor compilado a WebAssembly. `sh web/build.sh site` la deja
  en `site/`; hay que abrirla desde un servidor web. Necesita [TinyGo](https://tinygo.org) y `wasm-opt`, de binaryen.

Licencia MIT.
