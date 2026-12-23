# Pontos de inflexão de um polinômio

Um ponto de inflexão é um lugar onde um polinômio passa de crescente para decrescente, ou o contrário. Um gráfico suave pode se curvar apenas um número limitado de vezes, e seu grau indica quantas curvaturas são possíveis.

## O grau define o teto

A derivada de um polinômio de grau \(n\) tem grau \(n-1\). Esse único fato fornece o teto: um polinômio de grau \(n\) tem no máximo \(n-1\) pontos de inflexão.

Uma reta tem grau um e nenhuma curvatura. Uma parábola tem grau dois e uma curvatura. Uma cúbica pode se curvar duas vezes. O padrão continua, e nenhuma escolha de coeficientes pode superá-lo.

O teto é um máximo, não uma garantia. Uma cúbica pode ter duas curvaturas, uma curvatura ou nenhuma, dependendo de sua derivada ter dois zeros reais, um zero repetido ou nenhum zero real. O que o grau fixa é o maior número possível, não o número que o gráfico necessariamente tem.

## A derivada conta as curvaturas

Em um ponto de inflexão, o gráfico fica momentaneamente plano, então a derivada é zero ali. Os pontos de inflexão, portanto, estão entre as soluções de \(f'(x)=0\), e é por isso que o grau da derivada os controla.

Uma raiz da derivada nem sempre produz uma curvatura. Se a derivada toca o zero e permanece do mesmo lado, como em \(f(x)=x^3\) na origem, o gráfico se achata, mas continua se movendo na mesma direção. Essa raiz repetida consome grau sem acrescentar uma curvatura, então a contagem pode ser menor que o teto.

Para o maior número possível, todo zero da derivada é um zero simples e cada um muda o sinal da inclinação. Então as curvaturas ocorrem uma após a outra, e a contagem atinge o grau da derivada.

## Das curvaturas de volta ao grau

A relação também funciona ao contrário. Se um polinômio tem \(t\) pontos de inflexão, sua derivada deve ter pelo menos \(t\) zeros reais, então a derivada tem grau pelo menos \(t\). O próprio polinômio tem, então, grau pelo menos \(t+1\).

Esse é o menor grau possível, não o grau exato. Uma quártica pode ter três pontos de inflexão apenas se sua derivada for uma cúbica com três zeros reais, mas a mesma quártica pode ser escrita com termos extras que não acrescentam curvaturas. Extras como um deslocamento da interseção com o eixo y deslocam o gráfico sem mudar quantas vezes ele se curva.

Para usar a regra, conte as curvaturas e some um. Esse é o menor grau que pode produzir a figura. Para ir no sentido contrário, leia o grau e subtraia um. Esse é o maior número de curvaturas que o polinômio pode ter.
