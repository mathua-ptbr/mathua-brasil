# A reta de mínimos quadrados

## A reta que passa pelo meio

Ajustar uma reta aos dados significa escolher o coeficiente angular e o coeficiente linear que tornam as distâncias verticais até os pontos as menores possíveis. Elevar essas distâncias ao quadrado e somá-las fornece um único número a minimizar, e a reta que o minimiza é a reta de mínimos quadrados.

A solução tem forma fechada, e é por isso que um primeiro curso a calcula à mão em vez de por iteração.

## As fórmulas

O coeficiente angular é a covariância das duas variáveis dividida pela variância da entrada:

\[
m = \frac{\sum (x_i - \bar{x})(y_i - \bar{y})}{\sum (x_i - \bar{x})^2},
\]

e a reta então passa pelo ponto das médias, o que determina o coeficiente linear. Vale lembrar, como verificação, que o ajuste passa pelo ponto médio.

## Por que ao quadrado

Elevar ao quadrado torna toda distância positiva, de modo que erros nas duas direções não podem se cancelar, e torna o problema diferenciável, de modo que o mínimo tem uma fórmula em vez de exigir uma busca. O custo é que um único valor atípico puxa a reta com muito mais força do que deveria.

Minimizar as distâncias absolutas em vez disso é mais robusto e não tem forma fechada, o que é o compromisso embutido em quase todo método de ajuste.
