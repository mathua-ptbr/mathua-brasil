# Teoremas de Sylow

**Subgrupo de Sylow $p$:** Para $|G| = p^k m$ com $p$ não dividindo $m$, um subgrupo de ordem $p^k$. Sylow garante que existe um, que todos são conjugados e que sua quantidade $n_p$ satisfaz $n_p \equiv 1 \bmod p$ com $n_p$ dividindo $m$.

## Resolvido: subgrupos de Sylow 2 de ordem 12

Para $|G| = 12 = 2^2 \cdot 3$:
1. Um subgrupo de Sylow 2 tem ordem 4: existe por Sylow.
2. $n_2$ divide 3 e é ímpar: $n_2 \in \{1, 3\}$.
3. Ou há um subgrupo de Sylow 2 normal, ou três conjugados entre si; a aritmética reduz a dois casos.

Assim, Sylow transforma "quais subgrupos existem?" em uma pequena lista finita de verificação.

## Resolvido: n_5 em um grupo de ordem 15

Para $|G| = 15 = 3 \cdot 5$:
1. Um subgrupo de Sylow 5 tem ordem 5.
2. $n_5$ divide 3 e $n_5 \equiv 1 \bmod 5$: candidatos 1, 3; apenas 1 serve.
3. Logo $n_5 = 1$: o subgrupo de Sylow 5 é único, portanto normal.

Assim, congruência mais divisibilidade podem forçar a normalidade sem nenhum trabalho adicional.

## Resolvido: possibilidades de n_3 em ordem 12

Para $|G| = 12$ novamente: $n_3$ divide 4 e $n_3 \equiv 1 \bmod 3$.
1. Divisores de 4: 1, 2, 4. Apenas 1 e 4 são congruentes a 1 módulo 3.
2. Logo $n_3 \in \{1, 4\}$: ou um subgrupo de Sylow 3 normal, ou quatro deles.
3. Ambos ocorrem em grupos distintos de ordem 12; as restrições são justas.

Assim, as condições de Sylow limitam a resposta de perto, mas não precisam determiná-la de forma única.
