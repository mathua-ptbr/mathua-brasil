# Ações de Grupo

**Ação de grupo:** $G$ age sobre $X$ quando cada $g$ permuta $X$ de forma compatível: $e$ fixa tudo e $(gh)x = g(hx)$. A órbita de $x$ é tudo o que é alcançável a partir de $x$; o estabilizador é o que fixa $x$.

## Resolvido: as órbitas particionam {1, 2, 3} sob S_3

Agindo por permutação das posições:
1. A partir de 1, alguma permutação envia $1 \to 2$ e outra envia $1 \to 3$: a órbita de 1 é todo o conjunto $\{1, 2, 3\}$.
2. Uma órbita cobre tudo, então a ação é transitiva, uma única órbita.
3. O estabilizador de 3 é o conjunto das permutações que fixam 3: $\{e, (1\,2)\}$, de ordem 2.

Assim, o teorema órbita-estabilizador se confirma: $3 \cdot 2 = 6 = |S_3|$.

## Resolvido: |D_4| a partir do teorema órbita-estabilizador

$D_4$ age sobre os 4 vértices do quadrado em uma única órbita:
1. Uma órbita de tamanho 4: a ação é transitiva.
2. O estabilizador de um vértice tem ordem 2 (a identidade mais a reflexão em relação à sua diagonal).
3. Logo $|D_4| = 4 \cdot 2 = 8$, a ordem do grupo surge da ação.

Assim, o teorema órbita-estabilizador transforma geometria (uma órbita, estabilizador pequeno) na ordem do grupo.

## Os tamanhos das órbitas variam

Pontos fixos são órbitas de tamanho 1; outras órbitas são maiores. Os tamanhos das órbitas sempre dividem $|G|$, mas órbitas diferentes de uma mesma ação não precisam coincidir; apenas a propriedade de partição é garantida.
