# simcola

Simulador de colas para consultorios (y cualquier lugar con fila y personas
que atienden: bancos, ventanillas, call centers). Responde preguntas como:

- ¿Cuántos médicos necesito para que casi nadie espere más de 20 minutos?
- ¿Qué tan tarde voy a terminar si llegan 10 pacientes por hora?
- ¿Cuánto cambia la espera si una consulta dura 15 minutos en promedio pero a
  veces se alarga mucho?

Es una simulación de eventos discretos escrita en Go, sin dependencias
externas. El motor está validado contra la solución exacta de teoría de colas
(Erlang C) en los casos donde esa solución existe.

## Uso

```bash
go run ./cmd/simcola -escenario scenarios/consultorio_basico.json -medicos 2-5
```

```
Consultorio básico: atención sin cita
Llegadas: 10.0 pacientes/h · Atención: lognormal media 15.0 min, cv 0.60 · Jornada: 8 h · Objetivo: esperar menos de 20 min
30 jornadas simuladas, semilla 42. Cada valor es la media ± el intervalo de confianza al 95%.

Médicos  Espera prom. (min)  Espera p90 (min)  Esperan de más  Utilización  Cola máx.   Tiempo extra (min)
2        75.4 ± 14.3         138.2 ± 25.7      78% ± 6         95% ± 1      21.5 ± 3.7  153.6 ± 33.2
3        12.7 ± 5.1          28.8 ± 9.2        21% ± 9         79% ± 4      7.9 ± 1.9   32.7 ± 12.0
4        1.9 ± 0.9           6.0 ± 2.2         1% ± 1          60% ± 4      3.5 ± 0.7   15.0 ± 4.0
5        0.6 ± 0.2           1.9 ± 1.1         0% ± 0          49% ± 3      2.4 ± 0.5   14.4 ± 4.2
```

Con 3 médicos el promedio de espera (12.7 min) cumple el objetivo, pero 1 de
cada 5 pacientes espera más de 20 minutos y se termina media hora tarde. Con
4 médicos casi nadie espera, a cambio de que los médicos estén ocupados el 60%
del tiempo. Esa decisión ya no es técnica, pero ahora se toma con números.

Opciones:

| Flag | Qué hace | Por defecto |
|---|---|---|
| `-escenario` | archivo JSON del escenario | obligatorio |
| `-medicos` | número o rango (`2-5`) para comparar | el del escenario |
| `-reps` | jornadas simuladas por fila | 30 |
| `-semilla` | semilla aleatoria; misma semilla, mismos números | 42 |

## Escenarios

```json
{
  "name": "Consultorio básico: atención sin cita",
  "doctors": 3,
  "arrivals_per_hour": 10,
  "service": { "type": "lognormal", "mean": 15, "cv": 0.6 },
  "open_hours": 8,
  "warmup_hours": 0,
  "target_wait_min": 20
}
```

- `service.type`: `exp`, `lognormal` (con `cv`, el coeficiente de variación)
  o `fixed`. Los tiempos van en minutos.
- `open_hours`: a esa hora se cierra la puerta. Quien ya está adentro se
  atiende; el tiempo que eso toma aparece como "tiempo extra".
- `warmup_hours`: horas iniciales que no se cuentan. En una jornada real va en
  0, porque el consultorio sí abre vacío.

Los campos desconocidos dan error, para que un error de tipeo no pase
silencioso.

## Cómo funciona

- **Eventos**: un heap ordena llegadas y fines de atención por tiempo. A
  igual tiempo se procesa primero el evento que se agendó antes, así la
  simulación es determinista.
- **Llegadas**: proceso de Poisson (tiempos entre llegadas exponenciales).
- **Fila**: única, el primero que llega es el primero que se atiende.
- **Métricas**: la espera se mide por paciente; el largo de la cola y la
  utilización se promedian en el tiempo, solo dentro de la ventana medida.
- **Réplicas**: cada jornada usa la semilla `semilla + i`. Los intervalos de
  confianza usan la t de Student entre réplicas, que son independientes entre
  sí. Dentro de una misma jornada las esperas no son independientes, así que
  calcular el intervalo con todos los pacientes juntos daría un intervalo
  engañosamente angosto.
- **Lognormal por media y CV**: es lo que uno sabe de un consultorio ("dura
  15 minutos, a veces el doble"), en vez de los parámetros μ y σ.

## Validación

Con llegadas Poisson y atención exponencial, el sistema es una cola M/M/c, que
tiene solución exacta (Erlang C). `internal/queueing` implementa la fórmula
con la recursión de Erlang B (la versión con factoriales se desborda con
muchos servidores), y el test `TestMatchesErlangCInSteadyState` corre 100 000
horas simuladas para tres configuraciones y exige menos de 5% de diferencia
con la teoría. Con 20 semillas distintas, el peor caso quedó por debajo de 3%.

```bash
go run ./cmd/simcola -escenario scenarios/validacion_mmc.json -medicos 3-4 -reps 10
```

```
Médicos  Espera prom. (min)  ...  Erlang C (min)
3        22.1 ± 1.8          ...  21.1
4        3.3 ± 0.2           ...  3.2
```

En una jornada de 8 horas que abre vacía la espera es menor que la de Erlang C
(12.7 contra 21.1 min con 3 médicos): la teoría supone que la fila lleva
funcionando para siempre. Para planificar un día real, la simulación es la
que sirve.

## Tests

```bash
go test ./...          # incluye la validación larga (~1 s)
go test -short ./...   # sin la validación larga
```

## Próximos pasos

- [ ] Citas programadas con inasistencias e impuntualidad, mezcladas con
      pacientes sin cita.
- [ ] Llegadas que cambian según la hora (pico de la mañana).
- [ ] Prioridades (urgencias) y pacientes que se van si esperan demasiado.
- [ ] Réplicas en paralelo.
- [ ] API HTTP y dashboard en React con la cola a lo largo del día.
- [ ] Buscar automáticamente el mínimo de médicos por turno que cumple el
      objetivo.
