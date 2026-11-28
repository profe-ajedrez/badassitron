# Línea base de calidad

Auditoría local del 28 de noviembre de 2026. La medición inicial usa
`4d6b470` con la configuración de esta ronda. Ambas mediciones usan Go 1.27.4
en Linux amd64, golangci-lint v2.15.0, Staticcheck v0.8.2 y govulncheck v1.10.0.
La base oficial de vulnerabilidades indicaba una actualización del
24 de noviembre de 2026.

| Comprobación | Inicial | Tras el saneamiento |
| --- | ---: | ---: |
| Formato y linters de golangci-lint | 10 | 0 |
| Staticcheck independiente | 16 | 0 |
| Vulnerabilidades alcanzables | 0 | 0 |
| Pruebas y detector de carreras | Pasan | Pasan |
| Cobertura de sentencias del módulo | 70,9 % | 71,5 % |
| Avisos de gosec | 231 | 231 |

Los 10 avisos de golangci-lint correspondían a cuatro comprobaciones de
errores, dos asignaciones redundantes y cuatro archivos con cambios de
formato. El oráculo ahora propaga fallos al escribir y al vaciar el búfer.
Las pruebas SQL comprueban el cierre de la conexión.

De los 16 avisos de Staticcheck, 14 correspondían a referencias necesarias
para conservar códigos y mensajes históricos de Jokruger. Cada referencia
tiene una excepción `SA1019` en su línea. Se corrigieron los otros dos
avisos en las herramientas de migración. El inventario de API resultó
idéntico antes y después, con y sin las etiquetas de compatibilidad.

## Revisión de gosec

Los avisos se conservaron en el informe JSON de `audit` con archivo,
línea y regla. Se compararon ambas mediciones por regla, archivo y
expresión. Los mismos 231 avisos aparecen en ambas.

| Regla | Avisos | Evaluación |
| --- | ---: | --- |
| G115 | 156 | 131 en pruebas con escalas y rangos acotados por los datos de prueba. En producción se revisaron las 25 conversiones de escalas, estados, magnitudes y acarreo. |
| G404 | 62 | Generadores con semilla fija usados en pruebas numéricas diferenciales y de propiedades. |
| G104 | 4 | Lecturas de `math/rand.Rand.Read` en las pruebas de `dec256` y `dec512`. El contrato del método garantiza que llena el búfer y devuelve error nulo. |
| G304, G703 | 9 | Lecturas y recorridos del verificador de arquitectura en el checkout que selecciona quien ejecuta el comando local. |

En G115, el límite de precisión o de longitud del parser acota las escalas.
Las magnitudes de `int64` negativo evitan desbordar el mínimo al desplazar
una unidad antes de negar. Los estados parten de un código de ocho bits y
el acarreo de `AddCarry` es cero o uno. La revisión no confirmó defectos
en los avisos de gosec.

La cobertura incluye bibliotecas, ejemplos y herramientas Go. El perfil y el
detalle por función se generan con el [comando de auditoría local](../../tools/release/README.md).

## Verificación

`check` y `audit` terminaron en cero. Una prueba con un archivo temporal mal
formateado produjo un hallazgo de lint y un resultado final distinto de cero.
Sin acceso a la base oficial, govulncheck se registró como error de ejecución.

`tools/release/verify.sh` pasó en una copia temporal, con las etiquetas de
compatibilidad, 5.243 casos congelados sin diferencias, el cliente externo y
los 13 ejemplos ejecutables. Esta verificación comprueba las sumas del módulo
publicado contra `go.sum`. El manifiesto de archivos `SHA256SUMS` ya presentaba
10 discrepancias en la revisión inicial.
