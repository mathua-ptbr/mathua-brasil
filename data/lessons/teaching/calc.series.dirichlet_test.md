# Teste de Dirichlet

**Teste de Dirichlet:** uma série cujos fatores são somas parciais limitadas e uma sequência monótona que tende a zero converge, estendendo o teste das séries alternadas para cancelamentos não alternados.

## As duas hipóteses

O teste de Dirichlet se aplica a uma série cujo termo é o produto de dois fatores. O primeiro fator deve ter somas parciais limitadas, o que fornece o cancelamento; o segundo deve decrescer monotonicamente até zero, o que fornece a redução do tamanho. Juntos, eles forçam a convergência mesmo quando o primeiro fator não tem limite algum, como mostra o seno do índice. O teste das séries alternadas é o caso especial em que o primeiro fator alterna entre um e menos um, cujas somas parciais são limitadas por um.

## O exemplo do seno

A série do seno do índice dividido pelo índice converge pelo teste de Dirichlet, ainda que o numerador não tenda a zero e a série não seja absolutamente convergente. As somas parciais do seno permanecem limitadas por uma constante, porque a soma de um número fixo de senos se telescopa por meio da fórmula do seno do arco metade, e o fator um sobre o índice decresce até zero. Este exemplo é a razão de existir do teste: nenhum outro teste padrão chega a uma conclusão aqui, porque os termos não são eventualmente positivos e a série dos valores absolutos diverge.

## O teste de Abel e a família

O teste de Abel é o resultado companheiro para um fator monótono que decresce até um limite positivo, em vez de zero. Subtraindo esse limite, resta um fator que tende a zero e, como as somas parciais do primeiro fator permanecem limitadas ao somarmos uma constante, o teste de Dirichlet se aplica ao restante. Os dois testes, juntamente com o teste das séries alternadas, formam a família dos testes de cancelamento, e escolher entre eles é uma questão de saber se o fator que encolhe tende a zero ou a um número positivo.
