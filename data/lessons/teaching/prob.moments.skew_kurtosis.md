# Assimetria e Curtose

Esta aula desenvolve a definição, o cálculo principal e a interpretação da ideia.

## Terceiro e quarto momentos

A média e a variância descrevem a localização e a dispersão. A assimetria usa o terceiro momento central e a curtose usa o quarto:

$$\mu_3=E[(X-\mu)^3],\qquad \mu_4=E[(X-\mu)^4].$$

Dividir pela potência correta do desvio padrão torna cada uma delas adimensional. A assimetria padronizada é $\mu_3/\sigma^3$, e a curtose padronizada é $\mu_4/\sigma^4$.

Uma distribuição simétrica tem assimetria zero. Uma cauda longa à direita dá assimetria positiva e uma cauda longa à esquerda dá assimetria negativa.

## Interpretando a assimetria

Quando uma distribuição tem assimetria à direita, a média costuma ser maior que a mediana, porque a cauda puxa a média para cima. Renda, tamanhos de cidades e tempos de espera são exemplos comuns. Quando a assimetria é à esquerda, a média costuma ser menor que a mediana.

A assimetria é uma propriedade da distribuição, não de uma única amostra. Uma estimativa amostral pode ser ruidosa, especialmente quando a amostra é pequena ou a cauda é pesada, então um histograma e um box plot devem acompanhar qualquer número isolado.

## Curtose em excesso

A curtose mede quanta probabilidade está nas caudas em relação a uma distribuição normal. A distribuição normal tem curtose padronizada 3, então a curtose em excesso subtrai 3 e resulta em zero para uma normal.

Uma curtose em excesso positiva significa caudas mais pesadas e um pico mais acentuado que a normal. Um valor negativo significa caudas mais leves e uma forma mais achatada. A distribuição uniforme tem curtose em excesso negativa, enquanto a distribuição exponencial tem curtose em excesso positiva.
