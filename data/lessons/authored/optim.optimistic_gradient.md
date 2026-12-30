# Gradiente otimista

O gradiente otimista prevê o próximo gradiente e usa a previsão no passo atual. Ele guarda o último gradiente, adiciona-o com sinal negativo ao atual e, assim, aproxima a correção do extragradiente com uma avaliação por passo.

## A extrapolação

A direção de atualização é o dobro do gradiente atual menos o gradiente anterior. Quando o gradiente varia lentamente, a extrapolação fica próxima do gradiente no ponto de teste, e a recorrência de dois passos amortece a oscilação.

## Condições de convergência

O método converge para operadores monótonos sob um limite de passo, como o extragradiente, e mantém um único gradiente na memória. A garantia é assintótica para a última iterada e em média para problemas monótonos gerais.

## Onde é usado

O treinamento de redes adversárias generativas e o imageamento primal-dual são os contextos comuns, pois ambos são problemas de sela com gradientes baratos e forte oscilação.

Para verificar sua compreensão, dobre o gradiente atual, assuma a monotonicidade e nomeie o treinamento adversário.

O gradiente otimista é o parente barato do extragradiente: um gradiente por passo, um vetor extra na memória e o mesmo amortecimento rotacional.
