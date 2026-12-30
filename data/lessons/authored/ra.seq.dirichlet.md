# Teste de Dirichlet

O teste de Dirichlet prova a convergência de uma série cujos fatores desempenham papéis diferentes. Um fator tem somas parciais limitadas e o outro decresce até zero.

## Soma por partes

A soma por partes reescreve \(\sum_{n=1}^N a_n b_n\) como \(A_N b_N + \sum_{n=1}^{N-1} A_n (b_n - b_{n+1})\), em que \(A_n\) é a \(n\)-ésima soma parcial dos \(a_n\). A identidade é o análogo discreto da integração por partes. Ela transfere a variação dos \(a_n\) para os \(b_n\).

## Somas parciais limitadas

Suponha que \(|A_n| \le M\) para todo \(n\), e que \(b_n\) decresça até zero. Então \(\left|\sum a_n b_n\right| \le 2M b_1\). A série converge, embora não necessariamente de forma absoluta. O fator dois vem da queda total da sequência decrescente.

## Exemplos condicionais

Tome \(a_n = \sin(nx)\) com \(x\) não sendo múltiplo de \(2\pi\). As somas parciais são limitadas por \(1/|\sin(x/2)|\), pois elas telescopam por meio da identidade de produto para soma. Com \(b_n = 1/n\), a série \(\sum \sin(nx)/n\) converge. Em \(x = \pi/2\), a soma é a série de Leibniz \(1 - 1/3 + 1/5 - \dots\), cujo valor é \(\pi/4\). A convergência absoluta falha em todo \(x\) desse tipo.

O teste de Dirichlet separa a oscilação do decaimento, e uma oscilação limitada multiplicada por um decaimento até zero ainda é somável.
