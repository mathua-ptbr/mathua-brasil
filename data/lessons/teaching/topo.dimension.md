# Dimensão de Recobrimento de Lebesgue

**Dimensão de recobrimento:** o menor $n$ tal que todo recobrimento aberto admite um refinamento no qual nenhum ponto pertence a mais de $n+1$ conjuntos. Então $\dim\mathbb{R}^n=n$, o conjunto de Cantor tem dimensão 0, e subespaços nunca excedem a dimensão do espaço ambiente.

## Resolvido: a reta tem dimensão 1

Mostre que $\dim\mathbb{R}=1$:

1. Recubra $\mathbb{R}$ com pequenos intervalos sobrepostos; refine de modo que nenhum ponto pertença a mais de 2 deles.
2. A ordem 1 sempre basta: cadeias de intervalos se sobrepõem apenas dois a dois.
3. A ordem 0 falha: um recobrimento conexo por abertos disjuntos é impossível.

Logo, a reta precisa de multiplicidade 2, o que dá $n=1$: a dimensão conta a multiplicidade de sobreposição menos um.

## Resolvido: o conjunto de Cantor tem dimensão 0

Refine qualquer recobrimento do conjunto de Cantor $C$:

1. $C$ é totalmente desconexo: seus pontos se separam por peças fechadas e abertas (clopen) em cada estágio finito.
2. Refine o recobrimento dado por peças clopen do estágio $k$ para $k$ grande; elas são duas a duas disjuntas.
3. A multiplicidade 1 basta, então a ordem 0 funciona.

Assim, compactos totalmente desconexos caem para a dimensão 0: nenhuma sobreposição é necessária.

## Resolvido: a dimensão é topológica

Conclua a invariância a partir da definição:

1. Um homeomorfismo leva recobrimentos abertos em recobrimentos abertos, preservando a multiplicidade do refinamento.
2. Portanto, ambos os espaços admitem exatamente o mesmo $n$ mínimo.
3. A invariância do domínio de Brouwer é o caso profundo: $\mathbb{R}^n$ e $\mathbb{R}^m$ diferem quando $n$ difere de $m$.

Logo, a dimensão é um invariante topológico; para espaços métricos separáveis, as três dimensões (de recobrimento, indutiva pequena e indutiva grande) coincidem, e o teorema de Menger-Nöbeling mergulha espaços métricos compactos $n$-dimensionais em $\mathbb{R}^{2n+1}$.
