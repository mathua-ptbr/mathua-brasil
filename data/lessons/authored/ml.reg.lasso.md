# Regressão Lasso

A regressão Lasso adiciona uma penalidade L1 aos mínimos quadrados. A penalidade encolhe os coeficientes e pode definir alguns deles exatamente como zero.

## A penalidade L1

A penalidade L1 é lambda vezes a soma dos valores absolutos dos pesos. Ela cresce linearmente com cada peso, em vez de quadraticamente. O valor da penalidade é calculado antes de o termo de dados ser combinado com ela.

## Limiar suave

Em uma dimensão, o coeficiente do lasso é o limiar suave da correlação de mínimos quadrados. Valores dentro da faixa de menos lambda a lambda tornam-se zero. Valores fora da faixa encolhem em direção a zero em lambda.

## O objetivo

O objetivo completo é um meio do resíduo ao quadrado mais a penalidade L1. Dobrá-lo elimina a fração e dá o resíduo ao quadrado mais duas vezes lambda vezes o valor absoluto do peso. Esta é a forma inteira usada nos exercícios.

As três seções formam uma cadeia: a primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto.

Uma resposta completa nomeia a relação, substitui as quantidades da questão e enuncia o resultado na linguagem do conceito. Quando um segundo cálculo estiver disponível, compare os dois resultados antes de prosseguir.
