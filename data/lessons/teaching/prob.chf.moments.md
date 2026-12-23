# Momentos a partir da Função Característica

**Momentos:** se a função característica é suficientemente diferenciável em zero, suas derivadas fornecem os momentos, \(\varphi'(0) = i E[X]\) e \(\varphi''(0) = -E[X^2]\).

## Diferenciando sob a esperança

Derivar a transformada em relação ao parâmetro traz para baixo um fator de \(iX\) a cada vez, de modo que as derivadas em zero codificam os momentos. A primeira derivada em zero é \(i\) vezes a média e a segunda é menos o segundo momento. Essa é a mesma ideia da função geradora de momentos, tornada segura pela exponencial limitada.

## Resolvido: a variância de Bernoulli

Uma variável que assume zero e um com probabilidade um meio cada tem transformada um meio mais um meio vezes a exponencial. Derivar duas vezes em zero dá o segundo momento um meio e a média um meio, então a variância é um meio menos um quarto, que é 0,25. A transformada carrega toda a sequência de momentos em suas derivadas na origem.

## Segundo momento e variância

A segunda derivada fornece o segundo momento diretamente, e a variância é o segundo momento menos o quadrado do primeiro. Como a transformada sempre existe, esses momentos podem ser lidos sempre que as derivadas existirem, mesmo quando a função geradora de momentos não converge. O único preço é a unidade imaginária, que desaparece na resposta real final.
