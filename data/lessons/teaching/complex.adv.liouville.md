# Teorema de Liouville

## Funções inteiras limitadas

O teorema de Liouville afirma que uma função inteira limitada é constante. Uma função inteira é analítica em todo o plano complexo, e limitada significa que seu módulo é no máximo algum número fixo em todos os pontos. O teorema é surpreendente porque funções diferenciáveis reais podem ser limitadas e não constantes, como o seno e o cosseno.

A demonstração usa a estimativa de Cauchy para a primeira derivada. Sobre uma circunferência de raio r em torno de qualquer ponto, a derivada é limitada pelo módulo máximo nessa circunferência dividido por r. Fazer r crescer faz a cota tender a zero, então a derivada se anula em todos os pontos. Uma função com derivada nula em um domínio conexo é constante.

Uma afirmação equivalente é que uma função inteira não constante é ilimitada. Essa forma costuma ser mais fácil de aplicar: se um problema fornece uma função inteira não constante e afirma uma cota global, a afirmação é falsa. Polinômios de grau positivo, a exponencial e o seno são todos ilimitados no plano complexo.

## A demonstração

A estimativa é o coração da demonstração. A analiticidade fornece uma série de potências em cada ponto, e a fórmula integral de Cauchy fornece a derivada como uma integral sobre uma circunferência. O módulo da integral é no máximo o comprimento da circunferência vezes o máximo do integrando, o que produz o fator de r no denominador.

Fazer o raio tender ao infinito é legítimo porque a função é inteira, então a circunferência pode ser escolhida tão grande quanto quisermos. A cota sobre a derivada tende a zero e, como o ponto era arbitrário, a derivada é identicamente nula. A conexidade do plano então força a função a ser constante.

O teorema tem uma recíproca em espírito: as constantes são exatamente as funções inteiras limitadas. Essa classificação é o primeiro passo em muitos argumentos. Por exemplo, se uma função inteira não assume um valor, pode-se compor com uma transformação de Möbius e aplicar Liouville para provar um resultado mais forte, o que conduz ao teorema de Picard.

## Crescimento polinomial

Uma generalização útil diz que, se uma função inteira cresce no máximo como uma constante vezes a n-ésima potência do módulo, então ela é um polinômio de grau no máximo n. A demonstração aplica as estimativas de Cauchy às derivadas de ordem n mais um e faz o raio tender ao infinito, forçando essas derivadas a se anularem.

Essa versão de crescimento polinomial explica por que funções inteiras com crescimento lento são tão rígidas. Uma função inteira limitada é o caso em que n é igual a zero. O crescimento linear força uma função afim, o crescimento quadrático força uma função quadrática, e assim por diante. A cota só precisa valer para módulo grande, pois uma região inicial finita é compacta e pode ser absorvida na constante.

Ao resolver problemas, identifique primeiro o expoente de crescimento. Se a hipótese fornece uma cota da forma C vezes o módulo elevado a n, a conclusão é um polinômio de grau no máximo n. Se a função também tem grau exatamente n conhecido, então ela deve ser um polinômio desse grau, e seu coeficiente líder frequentemente pode ser recuperado a partir de um limite.
