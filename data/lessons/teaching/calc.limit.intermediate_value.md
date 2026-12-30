# O Teorema do Valor Intermediário na Prática

**Teorema do valor intermediário:** uma função contínua em um intervalo assume todos os valores entre os valores nas extremidades, de modo que uma mudança de sinal força a existência de uma raiz.

## O que o teorema garante

Uma função contínua em um intervalo fechado atinge todos os valores entre os valores nas duas extremidades. A consequência prática é o teste de existência de raiz: se uma função contínua é negativa em algum ponto e positiva em outro, então ela passa por zero entre esses pontos, logo existe uma raiz. O teorema garante que a raiz existe; ele não diz onde, e não se aplica a uma função com uma descontinuidade no intervalo. A continuidade em todo o intervalo é a hipótese que não pode ser descartada, porque uma função com um salto pode pular um valor por completo.

## Transformando o teorema em aritmética

Para a equação da raiz quadrada, a função que subtrai uma constante do quadrado de sua entrada é contínua em toda parte e é negativa em zero e positiva depois da raiz desconhecida. O teorema do valor intermediário então diz que a raiz está no intervalo, e a própria equação diz que a raiz é a raiz quadrada da constante. Obter uma raiz dessa forma é uma única substituição quando as extremidades e o valor alvo são conhecidos, e é por isso que o teorema é estudado como um cálculo e não apenas como uma afirmação de existência.

## Bracketamento e o uso prático

Os solucionadores numéricos usam o teorema como licença para buscar. Todo método que começa com um intervalo de bracketamento, no qual a função tem sinais opostos nas duas extremidades, apoia-se no teorema para garantir que existe uma raiz dentro dele. A bissecção então divide o intervalo pela metade e preserva a mudança de sinal, de modo que o bracket sempre contém uma raiz. O teorema não garante unicidade, e uma função pode cruzar o eixo várias vezes dentro de um mesmo bracket, e é por isso que um solucionador que precisa de uma raiz específica recebe um bracket pequeno ou um bom palpite inicial.
