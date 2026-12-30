# A função dual de Lagrange

A função dual de Lagrange recebe multiplicadores e retorna o menor valor da lagrangiana sobre as variáveis primais. Para quaisquer multiplicadores que mantenham as restrições penalizadas na direção correta, esse valor é uma cota inferior para o ótimo primal. Maximizar a cota sobre os multiplicadores é o problema dual.

## Calculando a função dual

Forme a lagrangiana somando ao objetivo cada restrição multiplicada pelo seu multiplicador. Para multiplicadores fixos, minimize sobre as variáveis primais. Para um objetivo quadrático, o minimizador está disponível em forma fechada, de modo que o valor dual pode ser calculado exatamente. O resultado é um número para cada vetor de multiplicadores.

## Minimizando sobre uma variável primal

A minimização pode ser ilimitada inferiormente, o que torna o valor dual menos infinito e esse multiplicador inútil como cota. Caso contrário, o ponto estacionário da lagrangiana fornece o mínimo, e substituí-lo de volta elimina as variáveis primais. A expressão restante depende apenas dos multiplicadores.

## Encontrando uma cota dual

Qualquer vetor de multiplicadores viável fornece uma cota. Calcular a função dual em vários vetores e manter o maior fornece a melhor cota encontrada. O problema dual é a busca pelo maior deles, e a dualidade fraca garante que ele nunca excede o ótimo primal.

A função dual transforma restrições em preços e produz cotas que podem ser calculadas sem resolver o problema primal. É o objeto sobre o qual tanto a teoria da dualidade quanto os métodos de decomposição atuam.
