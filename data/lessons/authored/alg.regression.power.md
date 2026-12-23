# Regressão de potência

A regressão de potência ajusta um modelo \(y = a x^{b}\) a dados em que uma quantidade varia como uma potência de outra. Os dois parâmetros são o coeficiente principal e o expoente, e uma transformação logarítmica transforma o ajuste em uma reta.

## O expoente

Tomando logaritmos de ambos os lados, obtém-se \(\ln y = \ln a + b \ln x\). Nas variáveis logaritmizadas, o modelo é linear, e o expoente \(b\) é o coeficiente angular.

O expoente descreve quão rápido a saída cresce com a entrada. Um expoente 2 é um crescimento quadrático, um expoente 3 é cúbico, e um expoente \(1/2\) é um crescimento de raiz quadrada.

Para os pontos \((1, 2)\), \((2, 8)\) e \((3, 18)\), as razões \(8/2 = 4\) e \(18/2 = 9\) são \(2^2\) e \(3^2\). O expoente é 2.

## O coeficiente principal

O coeficiente \(a\) é o valor em \(x = 1\), porque \(1^{b} = 1\). Ele define a escala geral da curva sem alterar sua forma.

Quando os dados não incluem \(x = 1\), o coeficiente ainda pode ser obtido a partir de qualquer ponto, uma vez conhecido o expoente. Dividir o valor por \(x^{b}\) fornece \(a\).

No exemplo acima, o ponto \((1, 2)\) fornece \(a = 2\) diretamente. O modelo completo é \(y = 2x^2\), que reproduz todos os três pontos.

## Um valor previsto

A previsão substitui a nova entrada em \(y = a x^{b}\). O expoente é aplicado antes da multiplicação por \(a\), e a ordem importa.

Para \(y = 2x^2\), a previsão em \(x = 4\) é \(2 \times 16 = 32\). O mesmo modelo fornece 8 em \(x = 2\) e 18 em \(x = 3\).

Modelos de potência aparecem em geometria e física sempre que a área ou o volume varia com um comprimento. O expoente costuma ser um número inteiro pequeno ou uma fração simples, e o coeficiente carrega as unidades e o fator constante.
