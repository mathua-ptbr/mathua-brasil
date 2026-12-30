# Cálculos do Grupo Fundamental

**Grupo fundamental:** Para um espaço com ponto base $(X, x_0)$, $\pi_1(X)$ reúne as classes de homotopia de laços em $x_0$ sob concatenação. $\pi_1(S^1)$ é $\mathbb{Z}$ pelo número de enrolamento, $\pi_1(S^2)$ é trivial, $\pi_1(T^2)$ é $\mathbb{Z}\times\mathbb{Z}$.

## Resolvido: o toro

Calcule $\pi_1$ de $T^2=S^1\times S^1$:

1. Um laço no produto é um par de laços, um em cada fator círculo.
2. Cada fator contribui com seu número de enrolamento, um inteiro independente.
3. A concatenação soma os pares componente a componente.

Logo $\pi_1(T^2)$ é $\mathbb{Z}\times\mathbb{Z}$: os laços carregam dois números de enrolamento, um por fator.

## Resolvido: o plano duas vezes perfurado

Calcule $\pi_1$ de $X=\mathbb{R}^2$ menos $\{0, 1\}$:

1. O laço $a$ em torno de 0 e o laço $b$ em torno de 1; nenhum se contrai, pois sua punctura o impede.
2. Van Kampen sobre a união do plano menos 0 e do plano menos 1 não fornece relação alguma entre $a$ e $b$.
3. Portanto, todo laço é uma palavra única em $a$ e $b$.

Logo $\pi_1(X)$ é livre em 2 geradores: as puncturas contribuem com laços independentes sem relações.

## Resolvido: detectando conexidade simples

Teste se $S^2$ é simplesmente conexo:

1. Tome qualquer laço $w$ em $S^2$ e perturbe-o para evitar algum ponto $p$.
2. $S^2$ menos $p$ é um plano, onde $w$ se contrai a um ponto.
3. Assim, todo laço é nul-homotópico e $\pi_1(S^2)$ é trivial.

Logo $\pi_1$ trivial significa que todo laço se contrai; $S^1$ falha nisso, enquanto $S^2$ passa.
