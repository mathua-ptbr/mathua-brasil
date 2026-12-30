# Compacidade Local

**Localmente compacto:** $X$ é localmente compacto se todo $x$ tem uma vizinhança compacta, ou seja, um conjunto compacto que contém uma vizinhança de $x$. Todo espaço compacto é localmente compacto; $\mathbb{R}^n$ é localmente compacto por meio de bolas fechadas.

## Resolvido: a reta é localmente compacta

Encontre uma vizinhança compacta de $x$ em $\mathbb{R}$:

1. Tome o intervalo fechado $[x-e, x+e]$ para qualquer $e$ positivo pequeno.
2. Ele contém o intervalo aberto $(x-e, x+e)$, uma vizinhança de $x$.
3. Ele é fechado e limitado, logo compacto pelo teorema de Heine-Borel.

Assim, todo ponto real está dentro de uma vizinhança compacta, e o mesmo argumento da bola fechada funciona em $\mathbb{R}^n$.

## Resolvido: os racionais não são

Tente encontrar uma vizinhança compacta de 0 em $\mathbb{Q}$:

1. Qualquer vizinhança em $\mathbb{Q}$ tem a forma $(-e, e)$ intersectado com $\mathbb{Q}$.
2. Seu fecho em $\mathbb{R}$ é $[-e, e]$, que acrescenta irracionais fora de $\mathbb{Q}$.
3. Logo nenhuma vizinhança em $\mathbb{Q}$ tem fecho compacto dentro de $\mathbb{Q}$: a compacidade local falha em todo ponto.

Assim, $\mathbb{Q}$ não é localmente compacto em nenhum ponto; a completude do espaço ambiente importa.

## Resolvido: compactificação por um ponto

Compactifique um espaço de Hausdorff $X$ localmente compacto:

1. Acrescente um ponto no infinito, com as vizinhanças do infinito sendo os complementos de conjuntos compactos.
2. O resultado $X$ união $\{\infty\}$ é Hausdorff compacto e contém $X$ de forma densa.
3. Por exemplo, $\mathbb{R}$ união $\{\infty\}$ é homeomorfo a $S^1$.

Assim, a compacidade local é exatamente o que permite a um espaço crescer por um ponto e se tornar um espaço de Hausdorff compacto.
