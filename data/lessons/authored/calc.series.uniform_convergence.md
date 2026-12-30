# Convergência uniforme em um conjunto

A convergência uniforme controla toda uma família de funções de uma só vez. A convergência pontual fixa um \(x\) de cada vez, enquanto a convergência uniforme exige uma única cota que funcione para todo \(x\) do conjunto.

## Sequências de funções

Uma sequência \(f_n\) converge uniformemente para \(f\) em um conjunto \(S\) quando
\[
\sup_{x\in S}|f_n(x)-f(x)|\to0.
\]
O supremo é tomado antes do limite. Se o supremo se mantém afastado de zero, a convergência é apenas pontual.

Para \(f_n(x)=x^n\) em \([0,1]\), o limite pontual é zero para \(x<1\) e 1 em \(x=1\). O supremo de \(|f_n|\) é 1 para todo \(n\), logo a convergência não é uniforme. Em \([0,1/2]\) o supremo é \((1/2)^n\), que tende a zero.

## Séries de funções

Uma série de funções converge uniformemente quando sua sequência de somas parciais converge. O teste M de Weierstrass fornece uma condição suficiente direta. Se \(|f_n(x)|\le M_n\) para todo \(x\) e \(\sum M_n\) converge, então \(\sum f_n\) converge uniformemente.

O teste transforma uma questão sobre funções em uma questão numérica. Uma cota como \(1/n^2\) é somável, então a série é uniforme. Uma cota como \(1/n\) não é somável, e o teste não dá conclusão alguma.

## O teste do supremo

A definição e o teste M são duas visões da mesma ideia. A definição exige o supremo efetivo do resto. O teste M substitui esse supremo por uma cota numérica mais simples.

Quando uma série converge em um intervalo fechado pelo teste das séries alternadas, o resto é limitado pelo primeiro termo omitido. Se essa cota é independente de \(x\) e tende a zero, a convergência é uniforme. Em um intervalo semiaberto a mesma cota pode falhar no extremo, e é por isso que o extremo frequentemente decide a resposta.
