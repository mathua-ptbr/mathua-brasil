# Regressão ridge

A regressão ridge ajusta um modelo linear com uma penalidade sobre o tamanho dos coeficientes, trocando um pouco de viés por uma grande redução na variância.

## A penalidade ridge

O método dos mínimos quadrados ordinários minimiza a soma dos quadrados dos resíduos. A ridge minimiza essa soma mais \(\lambda \sum \beta_j^2\), de modo que coeficientes grandes têm um custo e o ajuste prefere coeficientes modestos. O intercepto normalmente não é penalizado. Com \(\lambda = 0\), o ajuste é o de mínimos quadrados, enquanto um \(\lambda\) grande leva cada coeficiente angular em direção a zero e o modelo se aproxima da média da resposta.

## A forma fechada

A solução é \(\hat{\beta} = (X^\top X + \lambda I)^{-1} X^\top y\), com I a identidade sobre os coeficientes penalizados. A diagonal adicionada torna a matriz invertível mesmo quando os preditores superam o número de observações, o que tornou a ridge útil para dados largos. Se a estimativa ordinária é 2,5 e a penalidade a reduz para 1,9, o viés adicionado é 0,6, enquanto a variância economizada costuma ser muito maior.

## Escolha de lambda

A penalidade é escolhida por validação cruzada, geralmente sobre uma grade como 0,01; 0,1; 1 e 10; o valor com o menor erro fora da amostra vence. Os preditores normalmente são padronizados primeiro, porque a penalidade trata um coeficiente de 0,2 em uma variável medida em milhares e um coeficiente de 2 em uma variável medida em unidades como desiguais apenas por causa da escala.

A ridge nunca zera um coeficiente exatamente, então é um suavizador, e não um seletor. Essa distinção decide quando ela é a ferramenta certa.
