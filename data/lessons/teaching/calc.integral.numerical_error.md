# Limites de erro para integração numérica

**Limite de erro:** o erro máximo garantido das regras do trapézio e de Simpson, obtido a partir de uma derivada do integrando e do tamanho do passo.

## De onde vem o limite

A regra do trapézio substitui a curva em cada subintervalo por uma corda. Repetir isso em cada subintervalo e somar os erros locais é o que deixa o erro global, e o erro local em um subintervalo é governado pela segunda derivada do integrando. Isso fornece um limite igual ao valor máximo da segunda derivada, vezes o cubo do comprimento do intervalo, dividido por doze vezes o quadrado do número de subintervalos. O limite é, portanto, menor quando a curva é mais reta e quando os subintervalos são mais finos.

## Dobrando os subintervalos

Como o erro do trapézio cai com o quadrado do número de subintervalos, reduzir o passo pela metade o diminui por um fator de aproximadamente quatro. Essa é a regra prática para escolher quantos subintervalos usar: calcule o limite, compare-o com a tolerância e aumente o número de subintervalos até que o limite fique abaixo da tolerância. A quarta potência do passo governa a regra de Simpson, de modo que ela converge mais rápido, ao custo de precisar de um valor extra da função por subintervalo.

## Interpretando a estimativa com honestidade

O limite usa o maior valor da segunda derivada no intervalo, que muitas vezes não é conhecido exatamente e precisa ele mesmo ser limitado. Um limite maior do que o necessário ainda é correto, apenas pessimista, e os refinamentos comparam estimativas sucessivas em vez de limitar a derivada. A mesma estrutura se repete para outras regras de quadratura, cada uma com sua própria ordem de derivada e potência do passo, de modo que entender um limite fornece o padrão para os demais.
