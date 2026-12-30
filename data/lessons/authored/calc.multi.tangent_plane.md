# O plano tangente e a aproximação linear

## O plano que acompanha a superfície

O plano tangente a uma superfície em um ponto é o plano que acompanha o valor da superfície e ambas as suas inclinações nesse ponto:

\[
z = f(a,b) + f_x(a,b)(x-a) + f_y(a,b)(y-b).
\]

É a versão em duas variáveis da reta tangente, e seus coeficientes são as duas derivadas parciais porque um plano tem uma inclinação em cada direção.

## Aproximação linear

Descartar os termos de ordem superior transforma o plano tangente em uma estimativa: perto do ponto, a variação da função é aproximadamente as duas derivadas parciais multiplicadas pelas duas variações das entradas.

É assim que um pequeno erro em cada entrada contribui para o erro na saída, o que é o mesmo conteúdo da propagação de erros em uma variável com uma segunda entrada acrescentada.

## Onde a aproximação é exata

Para uma função quadrática, a estimativa do plano tangente não é uma estimativa de modo algum: os termos de segunda ordem são exatamente o que o plano omite, e, para um passo de uma unidade, esses termos são constantes que a fórmula acaba incluindo.

Saber quando a aproximação é boa é a questão prática, e a resposta é que ela é tão boa quanto menores forem as derivadas segundas ao longo do passo dado.
