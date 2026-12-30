# Splines Cúbicas

**Spline cúbica:** um polinômio cúbico definido por partes que coincide com os dados nos nós e iguala suas primeira e segunda derivadas em cada nó, produzindo um interpolante suave sem oscilação de alto grau.

## Partes unidas suavemente

Em vez de um único polinômio passando por todos os pontos, uma spline usa uma cúbica em cada intervalo entre os nós. Em cada nó, as duas cúbicas vizinhas são ajustadas para coincidir em valor e em suas primeira e segunda derivadas, de modo que a curva inteira seja duas vezes diferenciável. Essa suavidade é o que faz as splines terem boa aparência e bom comportamento.

## Resolvido: as condições de contorno

A igualdade das derivadas fornece equações suficientes para todos os coeficientes desconhecidos, exceto dois, que as condições de contorno suprem. A spline natural define a segunda derivada como zero nos dois extremos, como se a curva fosse reta ali. Outras escolhas prescrevem uma inclinação nos extremos, e todas fornecem uma spline única.

## Por que as splines superam um único polinômio

Um único polinômio interpolador de alto grau pode oscilar entre os dados, como mostra o fenômeno de Runge. Partes de grau baixo não podem oscilar dessa forma, e o erro de uma spline cúbica em cada intervalo é proporcional à quarta potência do espaçamento entre os nós vezes a quarta derivada. As splines são, portanto, a ferramenta padrão para interpolação suave e computação gráfica.
