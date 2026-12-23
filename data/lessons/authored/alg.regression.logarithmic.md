# Regressão logarítmica

A regressão logarítmica ajusta um modelo \(y = a + b \ln x\) a dados que crescem rapidamente no início e depois se estabilizam. A saída é linear no logaritmo da entrada, então um gráfico em função de \(\ln x\) é uma reta.

## O coeficiente do logaritmo

O coeficiente \(b\) é a variação de \(y\) para cada aumento de uma unidade em \(\ln x\). Um \(b\) positivo significa que a saída ainda cresce, mas cada vez mais devagar.

Se \(x\) é multiplicado por \(e\), então \(\ln x\) aumenta em uma unidade, de modo que o valor ajustado aumenta em \(b\). Essa é a unidade natural para esse modelo.

Para os pontos \((1, 2)\), \((e, 5)\) e \((e^2, 8)\), os valores sobem 3 para cada unidade de \(\ln x\). O coeficiente é \(b = 3\).

## O intercepto

O intercepto \(a\) é o valor ajustado quando \(\ln x = 0\), o que acontece em \(x = 1\). Ele não é o valor em \(x = 0\), porque o logaritmo não está definido nesse ponto.

O intercepto determina a altura da curva. Alterar \(a\) desloca toda a reta ajustada para cima ou para baixo sem mudar sua inclinação.

No exemplo, o ponto em \(x = 1\) tem \(y = 2\), então \(a = 2\). O modelo é \(y = 2 + 3 \ln x\).

## Um valor previsto

A previsão substitui a nova entrada no logaritmo e depois aplica a regra linear. Para uma entrada da forma \(e^{k}\), o logaritmo é simplesmente \(k\).

Para \(y = 2 + 3 \ln x\), a previsão em \(x = e^{3}\) é \(2 + 3 \times 3 = 11\). Em \(x = e\) é 5, o que corresponde ao segundo ponto dos dados.

O modelo está definido apenas para entradas positivas. Uma regressão logarítmica, portanto, não pode descrever uma tendência que passe por zero ou por valores negativos, e essa restrição pertence ao modelo, e não ao procedimento de ajuste.
