# Espaços de Hausdorff

**Espaço de Hausdorff:** Um espaço $X$ é de Hausdorff (ou $T_2$) se quaisquer dois pontos distintos $x$ e $y$ possuem vizinhanças abertas disjuntas $U$ de $x$ e $V$ de $y$. A separação de Hausdorff torna os limites únicos.

## Definição

Teste a topologia indiscreta no conjunto $\{a, b\}$:

1. Os únicos abertos são o conjunto vazio e o conjunto inteiro $\{a, b\}$.
2. Qualquer vizinhança de $a$ é o conjunto inteiro, e qualquer vizinhança de $b$ é o conjunto inteiro.
3. Essas vizinhanças se intersectam, então $a$ e $b$ não admitem nenhum par disjunto: não é de Hausdorff.

Assim, o axioma tem força: com poucos abertos demais, pontos distintos não podem ser separados.

## Exemplos e não exemplos

Separe dois pontos na topologia cofinita em $\mathbb{R}$:

1. Tome $x$ e $y$ distintos; quaisquer abertos $U$ em torno de $x$ e $V$ em torno de $y$ deixam de fora apenas uma quantidade finita de pontos cada um.
2. A união dos dois conjuntos finitos deixados de fora é finita, então $U$ e $V$ compartilham todos os reais, exceto uma quantidade finita.
3. Portanto, $U$ intersecta $V$: a separação falha, e a topologia cofinita não é de Hausdorff.

Assim, espaços métricos e discretos passam facilmente, enquanto as topologias indiscreta e cofinita falham por falta de abertos disjuntos.

## Espaços métricos são de Hausdorff

Separe $x, y$ distintos em um espaço métrico com distância $d$:

1. Defina $r = d(x, y)/2$, um raio positivo, já que $x$ e $y$ diferem.
2. Tome as bolas $B$ em torno de $x$ e $C$ em torno de $y$, ambas de raio $r$.
3. Pela desigualdade triangular, nenhum ponto está a uma distância menor que $r$ de ambos, então $B$ e $C$ são disjuntas.

Assim, todo espaço métrico é de Hausdorff: a própria métrica constrói as vizinhanças separadoras.
