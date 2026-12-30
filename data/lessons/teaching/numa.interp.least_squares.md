# Mínimos quadrados

**Mínimos quadrados:** a reta ou curva que minimiza a soma dos quadrados das distâncias verticais aos dados, usada quando os pontos não podem ser ajustados exatamente por todos.

## Ajuste sem correspondência exata

Quando há mais pontos de dados do que graus de liberdade, nenhuma curva passa por todos eles, então o objetivo muda de uma correspondência exata para o melhor compromisso. O método dos mínimos quadrados mede o erro pela soma dos quadrados dos desvios verticais e escolhe a curva que a torna mínima. Elevar ao quadrado trata desvios positivos e negativos da mesma forma e torna a álgebra tratável.

## Exemplo resolvido: o coeficiente angular de uma reta

Para a reta y igual a a mais b x, a soma dos quadrados dos desvios é uma expressão quadrática nas duas incógnitas, de modo que pode ser minimizada diretamente. Subtrair as médias dos dados elimina o coeficiente linear da equação do coeficiente angular, deixando a soma centrada de x vezes y dividida pela soma centrada de x ao quadrado. Com pontos nos valores um, três e quatro sobre valores de x iguais a zero, um e dois, o coeficiente angular é três meios, que é 1,5.

## Por que os mínimos quadrados são populares

A estimativa por mínimos quadrados é única, fácil de calcular e tem uma interpretação estatística clara quando os desvios são erros independentes de variância igual. É o ajuste de máxima verossimilhança sob um modelo de erro gaussiano, razão pela qual é o padrão na ciência. Sua fraqueza é a sensibilidade a valores atípicos, pois um único desvio grande é elevado ao quadrado e pode dominar a soma.
