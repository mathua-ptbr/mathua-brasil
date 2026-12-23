# Correlação

A correlação resume a direção e a intensidade de uma associação linear entre duas variáveis quantitativas.

## Associação e sinal

Uma associação positiva significa que valores maiores de $x$ tendem a acompanhar valores maiores de $y$. Uma associação negativa significa que valores maiores de $x$ tendem a acompanhar valores menores de $y$.

O coeficiente de correlação $r$ está entre -1 e 1. Seu sinal indica a direção. Um valor próximo de 0 significa pouca associação linear.

Uma correlação de $r=0,9$ é uma associação positiva forte. Uma correlação de $r=-0,9$ é uma associação negativa forte. Ambas são igualmente fortes, porque a intensidade depende da distância até 0, e não do sinal.

## O coeficiente de correlação

Para dados emparelhados,

$$r = \frac{1}{n-1}\sum_{i=1}^{n}\left(\frac{x_i-\bar{x}}{s_x}\right)\left(\frac{y_i-\bar{y}}{s_y}\right).$$

Cada valor é convertido em uma distância padronizada em relação à sua média. Os produtos são grandes e positivos quando os pontos estão na mesma direção em relação às suas médias. Eles são grandes e negativos quando uma variável está acima da sua média enquanto a outra está abaixo.

Se todos os pontos estiverem exatamente sobre uma reta com coeficiente angular positivo, então $r=1$. Se todos os pontos estiverem exatamente sobre uma reta com coeficiente angular negativo, então $r=-1$.

## Correlação não é causalidade

Uma correlação forte não prova que uma variável causa a outra. As vendas de sorvete e as mortes por afogamento se correlacionam porque ambas aumentam no clima quente. O calor é uma variável oculta.

A correlação também ignora relações curvas. Uma parábola perfeita pode ter $r=0$ mesmo que $y$ seja completamente determinado por $x$. Sempre faça o gráfico dos dados antes de confiar em um único número.
