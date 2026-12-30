# Predição a partir de um modelo ajustado

## Substituindo no modelo

Uma vez que um modelo foi ajustado, a predição é aritmética: coloque a nova entrada na fórmula e calcule. Para a reta \(\hat{y} = 3x + 2\), a predição para uma entrada de 4 é 14.

Esse é todo o cálculo, e é o passo que vale a pena verificar primeiro quando as predições de um modelo parecem erradas, porque o ajuste é a parte que não tem um erro óbvio a identificar.

## O que uma predição não é

Uma predição é uma estimativa do resultado médio naquela entrada, não uma promessa sobre qualquer caso individual. A reta ajustada diz o que o modelo espera, e a dispersão dos dados em torno dela é a incerteza que a predição não contém.

Relatar uma predição sem essa dispersão é a forma mais comum de se confiar demais em um modelo ajustado.

## Extrapolação

Um modelo ajustado em um intervalo de entradas não diz nada confiável fora dele. Uma reta traçada a partir dos dados dessas entradas se estenderá alegremente além delas, e quanto mais se estende, menos a resposta significa, porque nada no ajuste restringiu o comportamento ali.

A verificação é comparar a nova entrada com o intervalo dos dados de treino antes de usar a predição, e dizer isso quando ela estiver fora.
