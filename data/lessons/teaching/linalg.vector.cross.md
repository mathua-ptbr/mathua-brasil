# O produto vetorial

**Produto vetorial:** Para $u = (u_1,u_2,u_3)$ e $v = (v_1,v_2,v_3)$ em $\mathbb{R}^3$, $u \times v = (u_2v_3 - u_3v_2,\; u_3v_1 - u_1v_3,\; u_1v_2 - u_2v_1)$. O resultado é perpendicular a ambos os fatores, e seu comprimento é a área do paralelogramo que eles determinam.

## Um vetor perpendicular a ambos os fatores

A fórmula é o determinante de uma matriz simbólica cuja primeira linha é a base canônica. Trocar os fatores troca duas linhas, então $v \times u = -(u \times v)$: o produto é anticomutativo, e $u \times u = 0$.

## Resolvido: calculando um produto vetorial

1. $(1,2,3) \times (0,1,0) = (2\cdot0 - 3\cdot1,\; 3\cdot0 - 1\cdot0,\; 1\cdot1 - 2\cdot0) = (-3,0,1)$.
2. Verifique a perpendicularidade: $(-3,0,1) \cdot (1,2,3) = -3 + 0 + 3 = 0$ e $(-3,0,1) \cdot (0,1,0) = 0$.
3. $(1,0,1) \times (0,1,1) = (-1,-1,1)$.

## Comprimento, área e orientação

$\|u \times v\| = \|u\|\|v\|\sin\theta$, a área do paralelogramo, então o produto vetorial se anula exatamente quando os vetores são paralelos. A direção segue a regra da mão direita, e é por isso que o produto muda de sinal quando a ordem muda. Na física, o mesmo objeto fornece o torque e o momento angular.
