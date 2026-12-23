# A Lei da Esperança Total

**Lei da esperança total:** a média geral é a média das médias condicionais, $E[X] = E[E[X \mid Y]]$, em que a média externa usa a distribuição de $Y$.

## Calculando a média das médias condicionais

A lei diz que calcular uma média em fatias e depois tirar a média das médias das fatias com as probabilidades das fatias recupera a média original. Não é necessária independência, apenas que as fatias particionem os resultados. Esse costuma ser o caminho mais fácil quando o problema condicional é simples, mas o problema conjunto não é.

## Exemplo resolvido: dois grupos

Uma variável $Y$ vale um com probabilidade um meio, e a média condicional de $X$ é um quando $Y$ é zero e três quando $Y$ é um. A média geral é $(1/2)(1) + (1/2)(3) = 2$, o simples ponto médio. Probabilidades desiguais entre os grupos puxariam a resposta na direção do grupo maior.

## A propriedade da torre

Escrever a lei como $E[E[X \mid Y]] = E[X]$ enfatiza que condicionar e depois tirar a média é a identidade. Aplicando-a duas vezes, primeiro em $Y$ e depois em uma variável mais fina, chega-se telescopicamente à mesma média. Essa propriedade é o que faz da esperança condicional uma projeção de uma variável sobre a informação carregada por outra.
