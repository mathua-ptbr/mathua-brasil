# Teste de Abel

O teste de Abel multiplica uma série convergente por um fator limitado e monótono. O produto ainda converge, o que permite separar um fator difícil da série que carrega o cancelamento.

## O teste de Abel

Seja \(\sum a_n\) convergente e seja \(b_n\) limitada e monótona. Então
\[
\sum a_n b_n
\]
converge. O fator \(b_n\) pode ter limite não nulo, de modo que o teste não se limita a fatores que tendem a zero.

A demonstração usa soma por partes. As somas parciais de \(\sum a_n\) são limitadas porque a série converge, e o fator monótono tem variação limitada. Os termos de fronteira e a soma restante permanecem controlados.

## Fatores limitados e monótonos

Um fator como \(1/n\) ou \(e^{-n}\) decresce até zero. Um fator como \(1+1/n\) decresce até 1, enquanto \(3-1/n\) cresce até 3. Todos eles são limitados e monótonos, logo todos satisfazem a hipótese.

O que importa não é o limite de \(b_n\), mas as duas propriedades. Um fator ilimitado como \(n\) falha na hipótese mesmo sendo monótono. Um fator oscilante como \((-1)^n\) é limitado, mas não é monótono.

## Verificando a hipótese

Para aplicar o teste, verifique as duas condições separadamente. Primeiro decida se o fator permanece dentro de um intervalo finito. Depois decida se ele se move em uma única direção. Um fator que passa nos dois testes pode ser associado a qualquer série convergente.

Um fator que falha em qualquer das condições precisa de um argumento diferente. O teste de Abel é uma condição suficiente, de modo que uma falha não prova divergência. Significa apenas que este teste não consegue decidir a questão.
