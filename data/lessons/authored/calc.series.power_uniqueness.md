# Unicidade dos coeficientes de séries de potências

## Séries iguais e coeficientes iguais

Se duas séries de potências coincidem em um intervalo em torno do centro, seus coeficientes coincidem termo a termo. A série geométrica \(1/(1-x) = 1 + x + x^2 + \cdots\) força cada coeficiente a ser 1. Qualquer outra série igual à mesma função no intervalo de -1 a 1 deve, portanto, ter \(a_0 = 1\), \(a_1 = 1\) e \(a_2 = 1\).

## Derivação no centro

Derivar \(n\) vezes e substituir \(x = 0\) isola um coeficiente: \(a_n = f^{(n)}(0)/n!\). Para \(f(x) = e^{2x}\), isso dá \(a_3 = 8/6 = 4/3\), coincidindo com a expansão \(1 + 2x + 2x^2 + (4/3)x^3 + \cdots\). O centro importa, pois a mesma função expandida em 1 tem coeficientes diferentes.

## Consequências

A unicidade transforma identidades funcionais em identidades de coeficientes. De \(1/(1-x)^2 = \sum (n+1)x^n\), o coeficiente de \(x^3\) é 4, então a série de \((1-x)^{-2}\) fica determinada sem qualquer divisão. O mesmo procedimento resolve recorrências, pois uma função geradora expandida de duas maneiras deve coincidir em toda potência de \(x\).

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de prosseguir.
