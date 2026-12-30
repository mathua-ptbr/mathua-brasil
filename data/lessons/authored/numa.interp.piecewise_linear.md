# Interpolação linear por partes

A interpolação linear por partes une pontos de dados consecutivos com segmentos de reta. É simples, local e fácil de calcular.

## Entre dois nós

Em um intervalo entre \((x_0,y_0)\) e \((x_1,y_1)\), o interpolante é a reta que passa pelos extremos.

O valor no ponto médio é a média dos valores nos extremos. Isso decorre da linearidade.

A fórmula é a mesma da forma ponto-inclinação com o coeficiente angular do segmento.

## Coeficiente angular em um segmento

O coeficiente angular é \((y_1-y_0)/(x_1-x_0)\). Ele é constante no segmento e pode mudar abruptamente em um nó.

Uma grande variação de coeficiente angular significa um canto visível. A interpolação linear por partes é contínua, mas não é diferenciável nos nós.

O coeficiente angular é um quociente de diferenças, portanto é exato para o segmento linear.

## Encontrando o intervalo

Para calcular o valor em um ponto de consulta, primeiro localize o intervalo que o contém. O extremo esquerdo identifica o segmento.

O interpolante é local: alterar um valor de dado afeta apenas os dois segmentos adjacentes.

Uma busca binária torna a localização do intervalo rápida quando há muitos nós.
