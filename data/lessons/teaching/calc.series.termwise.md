# Diferenciação e Integração Termo a Termo

Dentro do intervalo de convergência, uma série de potências pode ser diferenciada e integrada termo a termo. A nova série mantém o mesmo raio de convergência.

## Diferenciando uma série de potências

Se \(f(x)=\sum a_n x^n\), então \(f'(x)=\sum n a_n x^{n-1}\) dentro do intervalo de convergência. O termo constante desaparece, e o coeficiente de \(x^{n-1}\) torna-se \(n a_n\).

Para \(f(x)=1+x+2x^2+3x^3\), a derivada é \(1+4x+9x^2\). O coeficiente de \(x^2\) na derivada é 9, que é três vezes o coeficiente de \(x^3\) na série original.

## Integrando uma série de potências

A integração termo a termo fornece \(\int f(x)\,dx=C+\sum a_n x^{n+1}/(n+1)\). O coeficiente de \(x^{n+1}\) é \(a_n/(n+1)\). A constante de integração é escolhida pela condição inicial.

Para \(f(x)=1+2x+3x^2\), a primitiva com valor zero na origem é \(x+x^2+x^3\). O coeficiente de \(x^3\) é um, que é o coeficiente original 3 dividido por 3.

## Quando as operações termo a termo são válidas

A diferenciação e a integração termo a termo são válidas dentro do intervalo de convergência porque a série converge uniformemente em todo subintervalo fechado ali. O raio de convergência não muda sob nenhuma das duas operações.

Os extremos exigem verificação separada. Uma série pode convergir em um extremo enquanto sua derivada diverge ali, ou a série integrada pode convergir em um ponto onde a original não convergia. Sempre teste os extremos com a série original e com a nova série.
