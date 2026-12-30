# Números de Bernoulli

## A função geradora

Os números de Bernoulli são os coeficientes em \(x/(e^x-1) = \sum B_n x^n/n!\). Expandir ambos os fatores em torno de zero os determina um a um: \(B_0 = 1\) a partir do termo constante, depois \(B_1 = -1/2\) a partir do coeficiente de \(x\). A série converge para \(|x| < 2\pi\), a distância até o polo mais próximo.

## Os primeiros números de Bernoulli

Os primeiros valores são \(B_0 = 1\), \(B_1 = -1/2\), \(B_2 = 1/6\), \(B_4 = -1/30\) e \(B_6 = 1/42\). A expansão fornece \(x/(e^x-1) = 1 - x/2 + x^2/12 - x^4/720 + \cdots\), de modo que \(B_2 = 2!/12 = 1/6\) e \(B_4 = -4!/720 = -1/30\), coincidindo com a lista.

## Os termos ímpares se anulam

Todo número de Bernoulli ímpar após o primeiro é zero. A razão é que \(x/(e^x-1) + x/2 = (x/2)\coth(x/2)\) é uma função par, então nenhuma potência ímpar sobrevive. A recorrência \(\sum_{k=0}^{n}\binom{n+1}{k}B_k = 0\) confirma isso: em \(n = 3\), a equação \(1 - 2 + 1 + 4B_3 = 0\) força \(B_3 = 0\).

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de prosseguir.
