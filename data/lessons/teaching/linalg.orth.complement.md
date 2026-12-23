# Complementos Ortogonais

**Complemento ortogonal:** Para um subespaço $U$ de um espaço com produto interno $V$, o complemento ortogonal $U^\perp$ é o conjunto de vetores ortogonais a todo vetor de $U$. É um subespaço, intersecta $U$ apenas no vetor nulo e, juntos, geram $V$.

## Vetores ortogonais a todo um subespaço

Verificar a ortogonalidade em relação a um conjunto gerador é suficiente: se $v$ é ortogonal a cada vetor da base de $U$, então é ortogonal a toda combinação linear. Em $\mathbb{R}^n$, isso se transforma em um sistema linear homogêneo cujas soluções formam $U^\perp$.

## Resolvido: complementos em R^3

1. Seja $U$ a reta gerada por $(1,0,0)$.
2. Um vetor $(x,y,z)$ é ortogonal a ela exatamente quando $x = 0$.
3. Esses vetores formam o plano $yz$, de dimensão 2.

Para o plano $x + y + z = 0$, o complemento ortogonal é a reta normal gerada por $(1,1,1)$, de dimensão 1.

## Dimensão e somas diretas

Todo vetor se decompõe de forma única como $u + u^\perp$, com $u \in U$ e $u^\perp \in U^\perp$, de modo que $V = U \oplus U^\perp$. Tomando dimensões, obtém-se $\dim U + \dim U^\perp = \dim V$, a identidade por trás da projeção e dos mínimos quadrados. Em $\mathbb{R}^n$, o complemento duplo retorna o subespaço original: $(U^\perp)^\perp = U$.
