<p align="center"><img src="assets/logo.svg" width="110" alt="ARA 1320 logo"></p>

# ARA 1320 · Curador de Fotografía Antigua

**Una pared de plata y sepia para las fotografías que cruzaron el siglo.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

ARA 1320 cura una colección de fotografía antigua: puntúa cada fotografía por estado de conservación, contexto documentado, personas identificadas, digitalización y rareza por edad, selecciona un conjunto variado para exposición entre técnicas y décadas, redacta pies de foto y enumera originales frágiles que deben digitalizarse antes de volver a manipularse.

## Qué hace

- Nota de exposición por fotografía (estado, contexto, personas, digitalización, rareza)
- Selección variada entre técnicas y décadas, no solo las notas más altas
- Lista de prioridad de conservación: frágiles y sin digitalizar primero
- Panel, CLI y README trilingües EN/PT/ES; API local en 127.0.0.1:13200

## Cómo funciona la puntuación

Nota = estado (0–5 → 30) + contexto (0–5 → 30) + personas identificadas (15) + digitalizada (10) + rareza por edad, anterior a 1900 en lo alto (15). El conjunto de exposición se elige con avidez, con bonus para técnica o década aún fuera de la pared.

## Demostración sin conexión

La demostración es determinista y sin conexión: datos ficticios fijos, fecha de referencia fija (2026-12-17). Nunca toca la red.

| Fotografía de la demostración | Nota del curador |
|---|---|
| Grandmother's studio portrait (1948) | exhibition pick |
| Main street, glass negative (1910) | fragile — digitise first |
| Tintype of two brothers (1892) | rarity bonus |

![El panel local](assets/print.png)

![Gráfico generado por el propio código](assets/grafico.svg)

## Cómo ejecutarlo

```sh
./bin/ara1320 demo            # deterministic offline demo (JSON)
./bin/ara1320 curate exemplo/fotos.json   # analyse your own file
./bin/ara1320 grafico assets/grafico.svg
./bin/ara1320 serve           # http://127.0.0.1:13200
./bin/ara1320 --version
make check                   # tests + chart diff + demo + example
```

El panel es trilingüe (EN por defecto, selector PT/ES con preferencia guardada) y la CLI acepta `--lang en|pt|es` para notas y detalles.

## Formato de entrada

Un array JSON (o `{"photos": [...]}`) con `id`, `title`, `year`, `technique`, `condition` (0–5), `context` (0–5), `peopleKnown`, `digitized`. Opcional: `{"slots": 5, "photos": [...]}` define el tamaño de la pared.

```json
[
  {
    "id": "retrato-avo",
    "title": "Grandmother's studio portrait",
    "year": 1948,
    "technique": "gelatin silver",
    "condition": 4,
    "context": 5,
    "peopleKnown": true,
    "digitized": true
  },
  {
    "id": "porto-1962",
    "title": "Harbour workers at dawn",
    "year": 1962,
    "technique": "gelatin silver",
    "condition": 3,
    "context": 4,
    "peopleKnown": false,
    "digitized": true
  },
  {
    "id": "rua-1910",
    "title": "Main street, glass negative",
    "year": 1910,
    "technique": "glass negative",
    "condition": 2,
    "context": 5,
    "peopleKnown": false,
    "digitized": false
  },
  {
    "id": "familia-praia",
    "title": "Family at the beach",
    "year": 1971,
    "technique": "colour print",
    "condition": 4,
    "context": 3,
    "peopleKnown": true,
    "digitized": true
  },
  {
    "id": "casamento",
    "title": "Wedding group, hand-coloured",
    "year": 1955,
    "technique": "hand-coloured",
    "condition": 3,
    "context": 5,
    "peopleKnown": true,
    "digitized": false
  },
  {
    "id": "fabrica",
    "title": "Factory floor panorama",
    "year": 1936,
    "technique": "gelatin silver",
    "condition": 2,
    "context": 3,
    "peopleKnown": false,
    "digitized": false
  },
  {
    "id": "escola-1988",
    "title": "School class photo",
    "year": 1988,
    "technique": "colour print",
    "condition": 5,
    "context": 4,
    "peopleKnown": true,
    "digitized": true
  },
  {
    "id": "tintype",
    "title": "Tintype of two brothers",
    "year": 1892,
    "technique": "tintype",
    "condition": 3,
    "context": 2,
    "peopleKnown": false,
    "digitized": false
  }
]
```

## API local

| Route | Description |
|---|---|
| `GET /` | Trilingual dashboard (EN default, PT/ES selector, preference saved) |
| `GET /api/health` | `{"ok":true,"agente":"ara1320","porta":13200}` |
| `GET /api/demo?lang=en\|pt\|es` | Deterministic demo result |
| `POST /api/curate?lang=en\|pt\|es` | Analyse a JSON body in the input format |

## Pruebas

```sh
make test
```

Las pruebas cubren la puntuación del núcleo, la validación, la demostración determinista, el gráfico, la API local y los tres idiomas (diccionarios EN/PT/ES con claves idénticas, selector de idioma con preferencia guardada y los tres README enlazados).

## Privacidad

El servidor escucha solo en `127.0.0.1`. Sin telemetría, sin CDN, sin llamadas externas, cero dependencias: solo la biblioteca estándar. Tus datos se quedan en tu máquina.

## Límites honestos

Las notas organizan un catálogo; no fechan, autentican ni valoran una fotografía, y estado/contexto son solo lo que registraste. Los procesos frágiles (negativos de vidrio, ferrotipos) necesitan manos de conservador, no solo una lista de prioridades: manipula por los bordes, guantes cuando corresponda, y digitaliza antes de exponer originales.

## Licencia

MIT: consulta [LICENSE](LICENSE).
