# Esperança de uma Função

**Lei do estatístico inconsciente:** Para uma função $g$, a esperança de $g(X)$ é $\sum g(x)p(x)$ no caso discreto e $\int g(x)f(x)\,dx$ no caso contínuo, sem primeiro encontrar a distribuição de $g(X)$.

## A lei do estatístico inconsciente

Para calcular a esperança de uma função de $X$ nunca é necessário conhecer a distribuição da nova variável. Cada valor de $X$ é ponderado pela sua própria probabilidade e transformado por $g$ ao mesmo tempo. Essa identidade é a razão pela qual o segundo momento, a variância e a função geradora de momentos são todos somas ou integrais rotineiras da variável original.

## Resolvido: o segundo momento

Uma variável discreta assume os valores zero, um e dois com probabilidades proporcionais aos pesos dois, três e cinco, de modo que as probabilidades são 0,2, 0,3 e 0,5. O segundo momento é $0 \cdot 0,2 + 1 \cdot 0,3 + 4 \cdot 0,5 = 2,3$. Os quadrados é que são ponderados, não os valores, que é exatamente o que a lei prescreve para $g(x) = x^2$.

## Linearidade e momentos

A esperança é linear: $E[aX + b] = aE[X] + b$ qualquer que seja a distribuição, e o mesmo vale para somas de variáveis aleatórias mesmo quando elas são dependentes. A linearidade é o que faz da média amostral uma estimativa não viesada da média populacional. Os momentos de ordem superior são calculados da mesma forma, e a coleção de momentos, quando existe, determina muitas distribuições.
