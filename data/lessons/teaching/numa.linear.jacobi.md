# O Método de Jacobi

**Método de Jacobi:** resolver cada equação de um sistema linear para a sua própria incógnita usando valores da varredura anterior, e repetir até que os valores se estabilizem.

## Iterar em vez de eliminar

Em vez de eliminar incógnitas diretamente, o método de Jacobi resolve a primeira equação para a primeira incógnita, a segunda para a segunda, e assim por diante, usando apenas valores da varredura anterior. Cada varredura produz um novo vetor a partir do antigo. Quando os valores param de mudar, o sistema está resolvido.

## Exemplo resolvido: um passo de varredura

Para a equação quatro x mais y igual a nove, com o valor anterior de y igual a um, o novo x é nove menos um, tudo sobre quatro, que é dois. As outras equações são tratadas da mesma forma para completar a varredura. Os novos valores não são usados até que a próxima varredura comece, o que distingue Jacobi de Gauss-Seidel.

## Convergência e sua condição

A iteração de Jacobi converge quando a matriz é estritamente diagonal dominante, ou seja, cada entrada da diagonal é maior em valor absoluto do que a soma das outras em sua linha. Uma matriz diagonal dominante também tem solução única, então o método é seguro nesse caso. Para matrizes gerais a iteração pode divergir, e é por isso que a dominância diagonal é o teste usual.
