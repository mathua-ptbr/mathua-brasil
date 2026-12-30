# Homotopia e Grupo Fundamental

**Homotopia:** Uma deformação contínua $H:X\times[0, 1]\to Y$ com $H(x, 0)=f(x)$ e $H(x, 1)=g(x)$. Laços a menos de homotopia formam o grupo fundamental $\pi_1(X)$ sob concatenação.

## Resolvido: número de enrolamento no círculo

Classifique um laço $w$ em $S^1$ que dá duas voltas:

1. Levante $w$ para o recobrimento universal $p:\mathbb{R}\to S^1$ começando em 0; o levantamento termina em 2.
2. Um laço que dá uma volta se levanta terminando em 1; dando $n$ voltas termina em $n$.
3. Laços homotópicos se levantam para o mesmo ponto final, então o inteiro do ponto final é o invariante de homotopia.

Assim, $\pi_1(S^1)$ é $\mathbb{Z}$: cada laço carrega um número de enrolamento inteiro, e laços homotópicos compartilham esse número.

## Resolvido: a esfera é simplesmente conexa

Contraia um laço $w$ em $S^2$:

1. $w$ deixa de passar por pelo menos um ponto $p$ após uma pequena perturbação (um laço é unidimensional).
2. $S^2$ menos $p$ é homeomorfo ao plano, onde o laço se contrai a um ponto.
3. Portanto, $w$ é nul-homotópico em $S^2$.

Assim, $\pi_1(S^2)$ é trivial: todo laço se contrai, ao contrário do que ocorre no círculo.

## Resolvido: aplicações no espaço euclidiano

Compare duas aplicações $f, g:X\to\mathbb{R}^n$:

1. Defina $H(x, t)=(1-t)f(x)+tg(x)$, a homotopia em linha reta.
2. Cada $H(x, t)$ permanece em $\mathbb{R}^n$, pois este é um espaço vetorial.
3. $H$ varia continuamente de $f$ até $g$.

Assim, quaisquer duas aplicações em $\mathbb{R}^n$ são homotópicas: alvos euclidianos não enxergam nenhuma distinção de homotopia.
