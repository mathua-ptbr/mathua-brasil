# Quadratura Gaussiana

**Quadratura gaussiana:** escolher tanto os nós quanto os pesos para construir uma regra com o menor número possível de pontos que seja exata para polinômios do mais alto grau possível.

## Escolhendo também os nós

As regras de Newton-Cotes fixam os nós igualmente espaçados e escolhem os pesos, mas a quadratura gaussiana escolhe também os nós. Com n nós há duas n grandezas livres, as posições e os pesos, de modo que a regra pode ser tornada exata para polinômios até o grau dois n menos um. Dois pontos são, portanto, exatos para cúbicas, e os nós são as raízes do polinômio de Legendre desse grau.

## Resolvido: dois pontos no intervalo padrão

No intervalo de menos um a um, a quadratura gaussiana de dois pontos usa os nós em mais e menos um sobre a raiz quadrada de três, com pesos iguais. Como os nós são simétricos, a estimativa para uma potência par é o dobro do valor no nó positivo. Para a quarta potência isso é o dobro de um nono, que é 0,222222, enquanto a integral exata é dois quintos.

## Por que é a mais eficiente

A quadratura gaussiana atinge o mais alto grau de exatidão possível para um dado número de avaliações da função, o que a torna a regra de escolha para integrandos suaves. Seu preço é que os nós e os pesos precisam ser tabelados ou calculados, e os nós ficam estritamente dentro do intervalo, o que é inconveniente quando o integrando só está definido em parte dele. Variantes com uma função peso tratam integrais em intervalos infinitos.
