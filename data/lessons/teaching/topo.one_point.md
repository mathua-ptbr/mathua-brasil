# Compactificação por um ponto

**Compactificação por um ponto (de Alexandroff):** Para $X$ localmente compacto de Hausdorff, forme $X^*=X$ união $\{\infty\}$, em que as vizinhanças de $\infty$ são os complementos dos conjuntos compactos. Então $X^*$ é compacto de Hausdorff e contém $X$ de forma densa.

## Resolvido: a reta se fecha em uma circunferência

Compactifique $\mathbb{R}$ por um ponto:

1. Os conjuntos compactos em $\mathbb{R}$ são exatamente os conjuntos fechados e limitados.
2. Uma vizinhança de $\infty$ é, portanto, $(-\infty, a)$ união $(b, \infty)$ mais $\infty$: ambas as caudas ao mesmo tempo.
3. Enviar $x$ à sua imagem estereográfica e $\infty$ ao polo norte faz corresponder essas vizinhanças a arcos da circunferência.

Assim, $\mathbb{R}$ união $\{\infty\}$ é homeomorfo a $S^1$: as duas extremidades se juntam no infinito.

## Resolvido: o plano se fecha em uma esfera

Repita para $\mathbb{R}^2$:

1. Os complementos de discos fechados grandes, mais $\infty$, formam as vizinhanças do infinito.
2. A projeção estereográfica envia cada uma dessas vizinhanças a uma calota em torno do polo norte.
3. A bijeção se estende continuamente nos dois sentidos.

Assim, $\mathbb{R}^2$ união $\{\infty\}$ é homeomorfo a $S^2$; um ponto compactifica o plano em uma esfera.

## Quando a compactificação falha

Tente o procedimento em $\mathbb{Q}$:

1. $\mathbb{Q}$ não é localmente compacto: nenhum ponto tem uma vizinhança compacta dentro de $\mathbb{Q}$.
2. As vizinhanças de $\infty$ dadas por complementos de compactos então falham em separar $\infty$ dos pontos de $\mathbb{Q}$.
3. O resultado não é compacto de Hausdorff, logo Alexandroff exige compacidade local.

Assim, a construção é precisa: entra localmente compacto de Hausdorff, sai compacto de Hausdorff; espaços já compactos não ganham nada.
