# Cancelamento Catastrófico

**Cancelamento:** a perda de algarismos significativos iniciais quando dois números quase iguais são subtraídos, o que amplifica o erro relativo já presente nas entradas.

## Subtração de números próximos

Se dois números coincidem em seus primeiros vários algarismos, a subtração cancela esses algarismos e deixa um resultado formado principalmente pelos algarismos que eram incertos. O erro absoluto permanece inalterado, mas o resultado é pequeno, de modo que o erro relativo explode. A amplificação é aproximadamente a soma das ordens de grandeza dividida pela ordem de grandeza da diferença.

## Resolvido: uma diferença próxima

Subtrair novecentos e noventa e nove de mil e um dá dois, um resultado com um algarismo significativo, enquanto cada entrada carregava pelo menos quatro. O fator de amplificação é dois mil dividido por dois, que é mil, de modo que um erro relativo de entrada de uma parte em um milhão torna-se um erro de saída de uma parte em mil.

## Evitando o cancelamento

O cancelamento muitas vezes é evitável reorganizando a álgebra antes de calcular. A fórmula de Bhaskara é o caso clássico: a menor raiz é calculada por meio de uma diferença de quantidades quase iguais, mas reescrevê-la como o produto das raízes dividido pela maior raiz elimina a subtração de números próximos. Bons algoritmos escolhem a forma estável de uma fórmula.
