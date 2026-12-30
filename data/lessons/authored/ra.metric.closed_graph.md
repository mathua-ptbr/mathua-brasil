# O teorema do gráfico fechado

O teorema do gráfico fechado fornece a continuidade a partir de uma condição de fechamento do gráfico. Ele se aplica a operadores entre espaços de Banach.

## Gráficos fechados

O gráfico de \(T\) é o conjunto dos pares \((x, Tx)\). Ele é fechado quando \(x_n \to x\) e \(T x_n \to y\) juntos forçam \(y = Tx\). Para um operador limitado o gráfico é fechado, pois a continuidade dá \(T x_n \to Tx\).

## Continuidade a partir do fechamento

Se \(X\) e \(Y\) são de Banach e o gráfico de um \(T\) linear é fechado, então \(T\) é limitado. O gráfico é um espaço de Banach sob a norma \(\|x\| + \|Tx\|\), e a projeção sobre \(X\) é uma bijeção limitada. O teorema da aplicação aberta então limita a outra projeção.

## Aplicações

A diferenciação em \(C^1[0,1]\) com a norma do supremo tem gráfico fechado e é ilimitada, pois \(\|D f_n\|/\|f_n\| = n\) para \(f_n(t) = \sin(nt)/n\). O espaço \(C^1\) com a norma do supremo não é completo, então o teorema não se aplica. Essa falha é exatamente o ponto do exemplo.

Verificar o fechamento é barato e verificar a continuidade é caro, e a completude é o que torna a troca legítima.
