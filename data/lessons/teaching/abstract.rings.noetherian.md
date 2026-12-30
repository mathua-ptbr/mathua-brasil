# Anéis Noetherianos

**Anel noetheriano:** Toda cadeia ascendente de ideais estaciona; equivalentemente, todo ideal é finitamente gerado. Noetheriano significa que a teoria dos ideais permanece finita: não há torres infinitas estritamente crescentes.

## Resolvido: a cadeia que falha em k[x_1, x_2, ...]

Construa $(x_1) \subset (x_1, x_2) \subset (x_1, x_2, x_3) \subset \cdots$:
1. Cada passo acrescenta uma variável nova que nenhum ideal anterior contém: $x_{n+1} \notin (x_1, \dots, x_n)$.
2. Logo, toda inclusão é estrita, para sempre.
3. Portanto, $k[x_1, x_2, \dots]$ não é noetheriano; infinitas variáveis derrotam a finitude.

Assim, não noetheriano significa que existe uma torre infinita concreta, e não uma falha abstrata.

## Resolvido: (6, 10) = (2) em Z

Encontre um gerador para o ideal $(6, 10)$:
1. Qualquer história de divisor comum: $d$ gera se, e somente se, $d = \gcd(6, 10)$.
2. $\gcd(6, 10) = 2$: de fato, $6 = 2 \cdot 3$ e $10 = 2 \cdot 5$, e $2 = 10 - 6$ está no ideal.
3. Portanto, $(6, 10) = (2)$: principal, como exige a estrutura noetheriana (aqui, DIP).

Assim, em um DIP todo ideal com vários geradores se reduz a um cálculo de MDC.

## Base de Hilbert

$R$ noetheriano implica $R[x]$ noetheriano: acrescentar uma variável preserva a finitude. Por indução, $k[x_1, \dots, x_n]$ é noetheriano para $n$ finito; apenas infinitas variáveis o quebram.
