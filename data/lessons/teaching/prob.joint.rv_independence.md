# Variáveis Aleatórias Independentes

**Independência:** duas variáveis aleatórias são independentes quando sua distribuição conjunta se fatora no produto das marginais em todos os pontos, e somente nesse caso.

## A fatoração

Independência significa $p(x, y) = p_X(x) p_Y(y)$ em todos os pares, com a mesma afirmação valendo para densidades. De forma equivalente, os eventos de que $X$ pertence a um conjunto e $Y$ pertence a outro são independentes para toda escolha dos dois conjuntos. A lei conjunta fica então totalmente reconstruída a partir das duas marginais.

## Resolvido: as esperanças se fatoram

Para variáveis independentes, a esperança de um produto se separa, $E[XY] = E[X]E[Y]$, porque a soma dupla se fatora. Duas variáveis de Bernoulli independentes com probabilidade de sucesso igual a um meio cada uma têm $E[XY] = 0,25$ e, portanto, covariância nula. A independência é a hipótese que faz muitas esperanças se reduzirem a produtos.

## Mais forte que a ausência de correlação

Covariância nula não implica independência. Se $X$ tem a mesma probabilidade de ser mais um ou menos um e $Y$ é o quadrado de $X$, a covariância é nula porque o produto se anula na média, mas $Y$ é uma função determinística de $X$, de modo que as duas são tão dependentes quanto duas variáveis podem ser. A independência é uma afirmação sobre toda a lei conjunta, não apenas sobre seus segundos momentos.
