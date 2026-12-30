# Sistemas predador-presa

**Sistema de Lotka-Volterra:** $x' = ax - bxy$ e $y' = -cy + dxy$, em que $x$ é a presa e $y$ o predador. A presa cresce por conta própria e é reduzida pelos encontros; o predador morre sem presas e cresce com os encontros.

## Duas populações acopladas

Os termos de interação $-bxy$ e $+dxy$ acoplam as equações. O sistema é não linear, mas seu equilíbrio não nulo é fácil de obter: faça $x' = 0$ para obter $y = a/b$, e faça $y' = 0$ para obter $x = c/d$.

## Resolvido: o equilíbrio não nulo

1. Tome $a=2$, $b=1$, $c=3$, $d=1$.
2. Fazer $y' = 0$ dá $x = c/d = 3$.
3. Fazer $x' = 0$ dá $y = a/b = 2$, logo o equilíbrio não nulo é $(3,2)$.

## Ciclos e linearização

Linearizar no equilíbrio não nulo dá um centro: os autovalores são puramente imaginários, então a linearização prevê órbitas fechadas. O sistema não linear também tem uma quantidade conservada, e suas órbitas são curvas de nível fechadas em torno do equilíbrio. Os ciclos predador-presa são, portanto, robustos nesse modelo, ao contrário das espirais que um foco estável produziria.
