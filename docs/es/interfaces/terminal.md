# En el terminal

Todo comando escribe su respuesta en el formato que elijas, con `-o`:

```bash
cops host list -o json
cops exec all -o text -- uptime
cops run site -o yaml > result.yaml
```

| Formato | Qué es |
|---|---|
| `pretty` | Colores, marcos y un resumen, para que lo leas. Es lo normal en un terminal |
| `text` | Columnas simples, una línea para cada cosa. Es lo normal en una tubería o en un archivo |
| `json` | Todos los datos, para otro programa |
| `yaml` | Los mismos datos de `json`, más fáciles de leer |
| `jsonpath='...'` | Solo la parte que pidas, una en cada línea |

En `cops exec`, `-o` va antes del `--`: lo que está después va al servidor.

Lo que cambia algo también responde, siempre con `kind`, `name` y `result`, que es una o dos palabras, como `created`, `deleted` o `unchanged`:

```bash
cops host create web1 192.0.2.10 --yes -o json
cops vault set db_password -o jsonpath='$.result' < password.txt
```

Solo algunos no aceptan `-o`: los que quedan abiertos, como `cops ui` y `cops ssh`, los del equipo de un servidor (`cops server`), los que muestran una clave nueva, y `cops approval approve`, que es solo para una persona.

## Con grep y awk

No tienes que elegir nada: en una tubería el texto ya es simple. Cada línea empieza con el nombre, y todo lo que salió mal dice `failed`:

```bash
cops run site | grep failed
cops host list | awk 'NR>1 {print $1}'
```

Los errores del propio `cops`, los avisos, lo que está haciendo y las preguntas de contraseña, no están en ese texto: van a la salida de error.

## Solo una parte

`jsonpath` saca solo lo que quieres, sin otro programa. Los textos salen sin comillas:

```bash
cops host list -o jsonpath='$[*].name'
cops exec all -o jsonpath='$.results[*].result.output' -- hostname
cops execution list -o jsonpath='$[?@.state=="running"].id'
```

`$` son todos los datos, `[*]` es cada uno de una lista, y `[?...]` elige algunos. Para saber los nombres, mira el mismo comando con `-o json`: son los de la [API](../internals.md). También acepta la forma de `kubectl`, como `jsonpath='{[*].name}'`.

## En un script

`cops run` y `cops exec` terminan con error cuando un servidor falla, en cualquier formato. Con `json`, `yaml` y `jsonpath`, todo viene de una vez, al final. Los valores de la caja fuerte, y tus claves de acceso, nunca están en los datos. Lo que respondió un comando sí está, así que cuida dónde lo guardas.
