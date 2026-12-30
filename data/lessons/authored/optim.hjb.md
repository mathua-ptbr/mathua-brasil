# A equação de Hamilton-Jacobi-Bellman

A programação dinâmica define uma função valor como o melhor custo restante a partir de um estado e um instante. A equação de Hamilton-Jacobi-Bellman é a equação diferencial parcial que a função valor satisfaz.

## A função valor

A função valor registra o custo ótimo até o horizonte a partir de cada estado e instante. Seu gradiente em relação ao estado é o costado, de modo que a função valor codifica toda a família de trajetórias ótimas de uma só vez.

## A equação

A equação iguala a zero a derivada temporal do valor mais o mínimo, sobre o controle, do hamiltoniano, com uma condição terminal no horizonte. O mínimo é tomado ponto a ponto, exatamente como na formulação hamiltoniana.

## Por que é difícil

A equação vive no espaço de estados, que cresce com a dimensão, e sua solução exige uma malha ou uma aproximação paramétrica. A maldição da dimensionalidade é a razão pela qual os métodos diretos frequentemente superam a programação dinâmica na prática.

Para verificar sua compreensão, registre o custo restante, derive em relação ao tempo e enfrente o crescimento do espaço de estados.

A equação de Bellman é exata e global, e seu custo é a malha do espaço de estados que a torna impraticável acima de algumas dimensões.
