# Planos de corte

Um plano de corte é uma inequação que todo ponto viável inteiro satisfaz e que a solução fracionária atual da relaxação viola. Adicionar cortes aperta a relaxação sem remover pontos inteiros. Repetir o processo desloca o ótimo da relaxação em direção ao envoltório inteiro.

## Testando um corte

Calcule o valor do corte na solução atual da relaxação. Se o lado esquerdo violar a inequação, o corte separa esse ponto. Em seguida, verifique que nenhum ponto viável inteiro a viola, o que é o que torna o corte válido. Um corte que separa, mas é inválido, pode remover o ótimo verdadeiro.

## Adicionando uma inequação válida

Uma inequação válida pode vir de uma implicação lógica do modelo, do arredondamento de uma restrição com coeficientes inteiros ou de uma família conhecida, como as inequações de cobertura. Ela é adicionada à relaxação e o problema de programação linear é resolvido novamente. O valor da função objetivo só pode melhorar em um problema de minimização.

## Decidindo se um corte é violado

Calcule o lado esquerdo menos o lado direito no ponto candidato. Uma diferença positiva para um corte do tipo menor ou igual significa violação. O tamanho da diferença mede o quão profundo o corte corta, e uma violação muito pequena pode ser ruído numérico em vez de um corte útil.

Os cortes são a forma como um solver aprende fatos globais sobre o conjunto inteiro. Eles reduzem a árvore que o branch and bound teria, de outra forma, de explorar.
