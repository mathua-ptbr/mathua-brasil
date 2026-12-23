# A distribuição de Cauchy

A distribuição de Cauchy tem densidade \(1/(\pi(1+x^2))\) centrada em sua mediana e não possui média finita, de modo que suas caudas são pesadas o suficiente para inviabilizar a média.

## Caudas pesadas

A densidade decai como \(1/x^2\), muito mais lentamente que a da normal, \(\exp(-x^2/2)\). A probabilidade de um valor além de 100 é cerca de 0,0064, então aproximadamente 6 observações em 1000 ficam a mais de 100 unidades do centro. Não existe média finita porque a integral de \(x f(x)\) diverge.

## Os quartis

A função de distribuição é \(F(x) = 1/2 + \arctan(x)/\pi\), então a mediana é 0 e os quartis resolvem \(\arctan(x) = \pm \pi/4\), o que dá \(x = \pm 1\). O intervalo interquartil é, portanto, 2 para a Cauchy padrão, independentemente de como a distribuição é deslocada, enquanto a variância não existe.

## Uma dispersão exemplificada

Tome 9 observações ordenadas: menos 8, menos 1, menos 0,4, menos 0,1, 0, 0,2, 0,5, 4 e 1000. A mediana é o quinto valor, 0, independentemente do que os extremos façam, enquanto a média é cerca de 111. Um único sorteio de 1000 desloca a média em mais de 100 e deixa a mediana inalterada.

Caudas pesadas não são um defeito do modelo, elas são o modelo. Um resumo que pressupõe variância finita é a ferramenta errada; a média não é um número que valha a pena relatar para tais dados.
