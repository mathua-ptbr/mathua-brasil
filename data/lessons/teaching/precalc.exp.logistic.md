# Modelos de Crescimento Logístico

## A fórmula logística

O modelo é P(t) = L / (1 + A e^(-kt)).
L é a capacidade de suporte do ambiente.
A e k definem o ponto de partida e a velocidade do crescimento.

O modelo logístico começa como um crescimento exponencial e depois se curva em direção a um teto. A curvatura aparece porque o fator 1 - P/L diminui à medida que a população se aproxima de L. Em um habitat restrito, esse teto geralmente é determinado por alimento, espaço ou resíduos.

## Lendo os parâmetros

A população inicial é L / (1 + A).
À medida que t cresce, o termo exponencial desaparece e P se aproxima de L.
Um k grande faz a população se aproximar da capacidade mais cedo.

Quando t é zero, o termo e^0 é igual a um, então o denominador é 1 + A e o valor inicial segue imediatamente. Quando t se torna grande, o termo exponencial tende a zero e o denominador tende a um, e é por isso que o modelo se estabiliza em L.

## Onde o crescimento é mais rápido

O ponto mais íngreme da curva está na metade da capacidade de suporte.
Abaixo de L/2 a população cresce mais rápido a cada período.
Acima de L/2 o crescimento desacelera à medida que o ambiente se satura.

A taxa de crescimento é o produto de k, da população atual e da fração não utilizada da capacidade. Esse produto é máximo quando a população é exatamente L/2. Decisões de colheita ou de conservação frequentemente usam esse ponto como referência.
