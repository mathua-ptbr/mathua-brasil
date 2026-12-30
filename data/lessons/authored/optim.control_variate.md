# Variáveis de controle

Uma variável de controle é uma quantidade aleatória com média conhecida que está correlacionada com o estimador. Subtraí-la e somar sua média reduz a variância sem alterar a esperança.

## O estimador

Para um gradiente amostral G e uma variável de controle H com média conhecida, o estimador corrigido é G - H + média(H). A correção é não viesada para qualquer H, e é eficaz quando H acompanha a parte de G que flutua.

## Escolha do coeficiente

Um coeficiente escalar escala a variável de controle. O coeficiente que minimiza a variância é a covariância de G e H dividida pela variância de H. Na prática, o coeficiente é estimado ou fixado a partir de uma execução piloto.

## A redução de variância

A variância restante é a variância original multiplicada por um menos o quadrado da correlação. Uma variável de controle que se correlaciona fortemente com o gradiente pode remover a maior parte do ruído a um custo quase nulo.

Para verificar seu entendimento, subtraia a variável, use a razão de covariâncias e eleve a correlação ao quadrado.

As variáveis de controle explicam por que os gradientes de snapshot funcionam. O snapshot é a variável de controle, sua média é o gradiente completo, e a correlação vem de calcular a mesma amostra em dois pontos próximos.
