# A Regra da Multiplicação

**Regra da multiplicação:** Para eventos com $P(A)$ positivo, $P(A \cap B) = P(A) \cdot P(B \mid A)$.

## Condicionando passo a passo

A probabilidade condicional $P(B \mid A)$ reescala a probabilidade de $B$ restringindo a atenção aos resultados em $A$. Multiplicar de volta por $P(A)$ restaura a escala correta e retorna a probabilidade conjunta. Esta é a definição de probabilidade condicional lida ao contrário, e é o primeiro passo de todo cálculo pela regra da cadeia em uma árvore de eventos.

## Resolvido: retirada sem reposição

Uma sacola tem vinte bolinhas de gude, dez delas vermelhas. Das bolinhas vermelhas, seis são grandes. Retirando uma bolinha ao acaso, a chance de ela ser vermelha é $10/20$, e dado que ela é vermelha a chance de também ser grande é $6/10$. A regra da multiplicação dá $P(\text{vermelha e grande}) = (10/20)(6/10) = 6/20 = 0,3$, que é simplesmente as seis bolinhas vermelhas grandes entre vinte.

## A regra da cadeia

Para uma lista de eventos a regra se estende a $P(A \cap B \cap C) = P(A)P(B \mid A)P(C \mid A \cap B)$. Cada fator condiciona a tudo que vem antes dele, de modo que o produto se telescopa na probabilidade da interseção. A regra da cadeia é o que permite a um modelo fatorar uma distribuição conjunta complicada em uma sequência de partes condicionais mais simples, uma decisão de cada vez.
