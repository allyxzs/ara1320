<p align="center"><img src="assets/logo.svg" width="110" alt="ARA 1320 logo"></p>

# ARA 1320 · Curador de Fotografia Antiga

**Uma parede de prata e sépia para as fotografias que atravessaram o século.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

O ARA 1320 faz a curadoria de um acervo de fotografia antiga: pontua cada fotografia por estado de conservação, contexto documentado, pessoas identificadas, digitalização e raridade pela idade, seleciona um conjunto variado para exposição entre técnicas e décadas, rascunha legendas e lista originais frágeis que devem ser digitalizados antes de serem manuseados de novo.

## O que faz

- Nota de exposição por fotografia (estado, contexto, pessoas, digitalização, raridade)
- Seleção variada entre técnicas e décadas, não só as maiores notas
- Lista de prioridade de conservação: frágeis e não digitalizadas primeiro
- Painel, CLI e READMEs trilíngues EN/PT/ES; API local em 127.0.0.1:13200

## Como funciona a pontuação

Nota = estado (0–5 → 30) + contexto (0–5 → 30) + pessoas identificadas (15) + digitalizada (10) + raridade pela idade, pré-1900 no topo (15). O conjunto da exposição é escolhido com ganância, com bônus para técnica ou década ainda fora da parede.

## Demonstração offline

A demonstração é determinística e offline: dados fictícios fixos, data de referência fixa (2026-12-17). Nunca toca a rede.

| Fotografia da demonstração | Nota do curador |
|---|---|
| Grandmother's studio portrait (1948) | exhibition pick |
| Main street, glass negative (1910) | fragile — digitise first |
| Tintype of two brothers (1892) | rarity bonus |

![O painel local](assets/print.png)

![Gráfico gerado pelo próprio código](assets/grafico.svg)

## Como rodar

```sh
./bin/ara1320 demo            # deterministic offline demo (JSON)
./bin/ara1320 curate exemplo/fotos.json   # analyse your own file
./bin/ara1320 grafico assets/grafico.svg
./bin/ara1320 serve           # http://127.0.0.1:13200
./bin/ara1320 --version
make check                   # tests + chart diff + demo + example
```

O painel é trilíngue (EN padrão, seletor PT/ES com preferência salva) e a CLI aceita `--lang en|pt|es` para notas e detalhes.

## Formato de entrada

Um array JSON (ou `{"photos": [...]}`) com `id`, `title`, `year`, `technique`, `condition` (0–5), `context` (0–5), `peopleKnown`, `digitized`. Opcional: `{"slots": 5, "photos": [...]}` define o tamanho da parede.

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

## Testes

```sh
make test
```

Os testes cobrem a pontuação do núcleo, a validação, a demonstração determinística, o gráfico, a API local e os três idiomas (dicionários EN/PT/ES com chaves idênticas, seletor de idioma com preferência salva e os três READMEs linkados).

## Privacidade

O servidor escuta só em `127.0.0.1`. Sem telemetria, sem CDN, sem chamadas externas, zero dependências — só a biblioteca padrão. Seus dados ficam na sua máquina.

## Limites honestos

As notas organizam um catálogo; não datam, autenticam nem avaliam uma fotografia, e estado/contexto são só o que você registrou. Processos frágeis (negativos de vidro, ferrótipos) precisam das mãos de um conservador, não só de uma lista de prioridades — manuseie pelas bordas, luvas quando apropriado, e digitalize antes de expor originais.

## Licença

MIT — veja [LICENSE](LICENSE).
