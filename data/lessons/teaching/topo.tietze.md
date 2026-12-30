# Teorema da Extensão de Tietze

**Extensão de Tietze:** Se $X$ é normal e $A$ é fechado em $X$, toda função contínua $f:A\to[0, 1]$ (ou $\mathbb{R}$) se estende a uma função contínua $F:X\to[0, 1]$ com $F=f$ em $A$. Essa propriedade de extensão caracteriza a normalidade.

## Resolvido: estendendo a partir de dois pontos

Estenda $f(0)=0$, $f(1)=1$ de $A=\{0, 1\}$ para todo o $\mathbb{R}$:

1. $A$ é finito, logo fechado, e $\mathbb{R}$ é normal, então o Teorema de Tietze se aplica.
2. Em [0, 1], defina $F(x)=x$, coincidindo com os dois valores prescritos.
3. Estenda constantemente fora: $F=0$ à esquerda de 0 e $F=1$ à direita de 1, contínua nas junções.

Assim, os dois valores prescritos se ampliam para uma função contínua global que coincide em $A$.

## Resolvido: Urysohn como corolário

Deduza o lema de Urysohn a partir do Teorema de Tietze:

1. Tome $A_0, A_1$ fechados disjuntos; sua união $A=A_0$ união $A_1$ é fechada.
2. Defina $f=0$ em $A_0$ e $f=1$ em $A_1$, contínua em $A$ já que as partes estão separadas.
3. O Teorema de Tietze estende $f$ para $F$ em todo o $X$: exatamente o separador de Urysohn.

Assim, o lema de Urysohn é o caso especial de dois conjuntos da extensão de Tietze.

## Quando o subconjunto não é fechado

Tente estender a partir de $A=\mathbb{Q}$ dentro de $\mathbb{R}$:

1. $A$ não é fechado: os irracionais são pontos de acumulação fora dele.
2. Uma função contínua e limitada $f$ em $\mathbb{Q}$ pode oscilar em direção a limites diferentes em um ponto de fronteira irracional.
3. Nenhuma função contínua global $F$ pode coincidir com todas essas $f$ ao mesmo tempo, então a extensão falha em geral.

Assim, a condição de fechado é essencial: o Teorema de Tietze exige que o subconjunto contenha seus pontos de acumulação.
